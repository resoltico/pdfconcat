# SPDX-License-Identifier: AGPL-3.0-only
"""Run native PDFConcat transitions against an exact-tag HTTPS fixture on isolated Linux or Windows."""

import argparse
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from pathlib import Path
import re
import shutil
import socket
import ssl
import subprocess
import sys
import tempfile
from threading import Thread
from urllib.parse import urlsplit

from release_transition import PLAN_ASSET, engine_asset, route
from tectrun_smoke import exercise_transition, isolated_env, powershell_command, transition_evidence
from tectrun_smoke_release import PRODUCT_URL, WINDOWS, collect_release, native_curl, public_https_env, release_target


HOST = "github.com"
LOOPBACK = "127.0.0.1"


def require_isolated_linux():
    if sys.platform != "linux":
        raise ValueError("Use a Linux container with only loopback networking (--network none).")
    # Some kernels register dormant tunnel interfaces in otherwise isolated namespaces.
    active = {name for _, name in socket.if_nameindex()
              if int(Path("/sys/class/net", name, "flags").read_text(), 16) & 1}
    if active != {"lo"}:
        raise ValueError("Use a Linux container with only loopback networking (--network none).")


def require_isolated_windows():
    result = subprocess.run([*powershell_command(), "-Command", """
$ErrorActionPreference = 'Stop'
$loopback = @(Get-NetIPAddress -IPAddress '127.0.0.1' -AddressFamily IPv4 |
    Select-Object -ExpandProperty InterfaceIndex)
if ($loopback.Count -ne 1) { throw 'Expected one IPv4 loopback interface.' }
$connected = @(Get-NetIPInterface -ConnectionState Connected |
    Where-Object { $_.InterfaceIndex -ne $loopback[0] })
$connected.Count
"""], env=public_https_env(), capture_output=True, check=True, text=True, timeout=30)
    if result.stdout.strip() != "0":
        raise ValueError("Disconnect every non-loopback interface in the disposable Windows guest before rehearsing.")


def require_isolated_network():
    if WINDOWS:
        require_isolated_windows()
    else:
        require_isolated_linux()
    addresses = {address[0] for _, _, _, _, address in socket.getaddrinfo(HOST, 443, type=socket.SOCK_STREAM)}
    if addresses != {LOOPBACK}:
        raise ValueError("Map github.com to 127.0.0.1 inside the isolated container.")


def require_native_windows():
    import ctypes

    kernel = ctypes.windll.kernel32
    kernel.GetCurrentProcess.restype = ctypes.c_void_p
    machine, native = ctypes.c_ushort(), ctypes.c_ushort()
    kernel.IsWow64Process2.argtypes = (ctypes.c_void_p, ctypes.POINTER(ctypes.c_ushort),
                                       ctypes.POINTER(ctypes.c_ushort))
    if not kernel.IsWow64Process2(kernel.GetCurrentProcess(), ctypes.byref(machine), ctypes.byref(native)):
        raise OSError("Could not verify the Windows rehearsal process architecture.")
    if machine.value:
        raise ValueError("Use Python native to the disposable Windows guest's architecture.")


def windows_curl_and_policy():
    require_native_windows()
    shell = powershell_command()
    policy, shell_version = subprocess.check_output(
        [*shell, "-Command", "Get-ExecutionPolicy; $PSVersionTable.PSVersion.ToString()"],
        env=public_https_env(), text=True, timeout=30).splitlines()
    if policy not in {"RemoteSigned", "Unrestricted", "Bypass"}:
        raise ValueError(f"Effective PowerShell policy {policy} blocks this rehearsal's unsigned saved launchers.")
    curl = subprocess.check_output([native_curl(), "-q", "--version"],
                                   env=public_https_env(), text=True, timeout=30).partition("\n")[0].strip()
    version = re.match(r"curl (\d+)\.(\d+)\.(\d+) ", curl)
    if not version or tuple(map(int, version.groups())) < (8, 4, 0) or "Schannel" not in curl:
        raise ValueError(f"Use native Windows system curl 8.4.0 or later with Schannel: {curl}")
    return {"tls_trust": "windows-schannel-store", "system_curl": curl, "powershell_policy": policy,
            "powershell": Path(shell[0]).name, "powershell_version": shell_version}


def create_linux_certificate(work):
    certificate, key = work / "certificate.pem", work / "private-key.pem"
    subprocess.run(["openssl", "req", "-x509", "-nodes", "-newkey", "rsa:2048", "-days", "1",
                    "-subj", f"/CN={HOST}", "-addext", f"subjectAltName=DNS:{HOST}",
                    "-keyout", key, "-out", certificate], env=public_https_env(),
                   stdout=subprocess.DEVNULL, stderr=subprocess.PIPE, check=True, timeout=30)
    return certificate, key


@contextmanager
def serve_fixture(prefix, assets, certificate, key):
    requests = []

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            requests.append(self.path)
            asset = assets.get(self.path.removeprefix(prefix)) if self.path.startswith(prefix) else None
            if asset is None:
                self.send_error(404)
                return
            self.send_response(200)
            self.send_header("Content-Length", str(asset.stat().st_size))
            self.end_headers()
            with asset.open("rb") as stream:
                shutil.copyfileobj(stream, self.wfile)

    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.minimum_version = ssl.TLSVersion.TLSv1_2
    context.load_cert_chain(certificate, key, password="")
    with ThreadingHTTPServer((LOOPBACK, 443), Handler) as server:
        server.socket = context.wrap_socket(server.socket, server_side=True)
        worker = Thread(target=server.serve_forever)
        worker.start()
        try:
            yield requests
        finally:
            server.shutdown()
            worker.join()


def require_negative_controls(url, fixture_trust, requests):
    command = [native_curl(), "-q", "--proto", "=https", "--tlsv1.2", "--fail", "--silent",
               "--show-error", "--connect-timeout", "5", "--max-time", "10"]
    unexpected = url + ".unexpected"
    missing = subprocess.run([*command, unexpected], env=dict(public_https_env(), **fixture_trust),
                             capture_output=True, timeout=15)
    if missing.returncode != 22 or requests != [urlsplit(unexpected).path]:
        detail = missing.stderr.decode(errors="replace").strip()
        if WINDOWS and not requests:
            raise ValueError("Native Schannel curl did not reach the HTTPS fixture. Check the disposable account's "
                             f"existing certificate trust and revocation policy. Curl exit {missing.returncode}: {detail}")
        raise ValueError(f"The HTTPS fixture did not reject a request outside its exact inventory: {detail}")
    requests.clear()

    # Windows authenticates the supplied certificate through already provisioned
    # OS trust. Use an IP hostname mismatch to check that identity is enforced.
    # Linux can independently omit its process-local trust anchor.
    untrusted_url = url.replace(HOST, LOOPBACK, 1) if WINDOWS else url
    untrusted = subprocess.run([*command, untrusted_url], env=public_https_env(), capture_output=True, timeout=15)
    if untrusted.returncode != 60 or requests:
        detail = untrusted.stderr.decode(errors="replace").strip()
        raise ValueError(f"The negative TLS control did not reject the certificate before HTTP: {detail}")


def verify_requests(requests, prefix, expected):
    if requests != [prefix + name for name in expected]:
        raise ValueError(f"Native engines used unexpected exact-tag HTTPS requests: {requests!r}.")
    requests.clear()


def rehearsal(candidate, historical, compatible, output, certificate_files, transport_details, selected_route=None):
    if output.exists() and (not output.is_dir() or any(output.iterdir())):
        raise ValueError("The controlled evidence directory must be empty.")
    if (historical.tag, historical.source, historical.archive_sha256) != (
            compatible.tag, compatible.source, compatible.archive_sha256):
        raise ValueError("The compatible fixture must use the historical product identity and native archive bytes.")
    if (compatible.tectrun_revision, compatible.engine_sha256) != (
            candidate.tectrun_revision, candidate.engine_sha256):
        raise ValueError("The compatible fixture must use the candidate Tectrun publisher and native engine.")

    system, arch = release_target()
    engine_name = engine_asset(candidate.tectrun_version, system, arch)
    launcher_name = candidate.launcher.name
    archive_name = candidate.archive.name
    base = f"{PRODUCT_URL}/{candidate.tag}/"
    prefix = urlsplit(base).path
    assets = {launcher_name: candidate.launcher, archive_name: candidate.archive,
              PLAN_ASSET: candidate.launcher.parent / PLAN_ASSET, engine_name: candidate.launcher.parent / engine_name}
    saved_requests = [engine_name, archive_name]
    scenarios = [
        ("cutover", historical,
         [launcher_name, *saved_requests, *saved_requests, launcher_name, *saved_requests]),
        ("compatible", compatible, [PLAN_ASSET, *saved_requests] * 2),
    ]
    with tempfile.TemporaryDirectory(prefix="pdfconcat-tls-") as temp:
        scratch = Path(temp)
        certificate, key = certificate_files or create_linux_certificate(scratch)
        fixture_trust = {} if WINDOWS else {"CURL_CA_BUNDLE": str(certificate)}
        with serve_fixture(prefix, assets, certificate, key) as requests:
            require_negative_controls(base + launcher_name, fixture_trust, requests)
            for mode, previous, expected in scenarios:
                if selected_route and mode != selected_route:
                    continue
                if route(previous.format, candidate.format) != mode:
                    raise ValueError(f"The supplied bundles do not form the {mode} rehearsal route.")
                work = scratch / mode
                work.mkdir()
                env = dict(isolated_env(work), **fixture_trust)
                previous_env = dict(env, PDFCONCAT_DOWNLOAD_BASE=str(previous.launcher.parent))
                outcomes = exercise_transition(candidate, previous, mode, work, env, previous_env)
                observed = list(requests)
                verify_requests(requests, prefix, expected)
                require_isolated_network()
                evidence = transition_evidence(candidate, previous, mode, "mirror", "controlled-https", outcomes)
                evidence["requests"] = observed
                evidence.update(transport_details)
                output.mkdir(parents=True, exist_ok=True)
                result = output / f"{mode}.json"
                with result.open("x", encoding="utf-8") as file:
                    print(json.dumps(evidence, sort_keys=True), file=file)
                print(f"Controlled HTTPS {mode} passed. Evidence written to {result}.", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--candidate", required=True, type=Path)
    parser.add_argument("--historical", required=True, type=Path)
    parser.add_argument("--compatible", required=True, type=Path)
    parser.add_argument("--evidence-dir", required=True, type=Path)
    parser.add_argument("--route", choices=("cutover", "compatible"), help="Rehearse just one transition route.")
    parser.add_argument("--tls-cert", type=Path, help="Windows fixture server certificate or chain in PEM format.")
    parser.add_argument("--tls-key", type=Path, help="Windows fixture server private key in unencrypted PEM format.")
    args = parser.parse_args()
    if WINDOWS and not (args.tls_cert and args.tls_key):
        parser.error("Windows requires --tls-cert and --tls-key for its preprovisioned Schannel trust.")
    if not WINDOWS and (args.tls_cert or args.tls_key):
        parser.error("Linux generates its process-local certificate and key.")
    require_isolated_network()
    if WINDOWS:
        details = windows_curl_and_policy()
        certificate_files = (args.tls_cert.resolve(strict=True), args.tls_key.resolve(strict=True))
    else:
        certificate_files = None
        details = {"tls_trust": "process-local-certificate"}
    rehearsal(collect_release(args.candidate.resolve()), collect_release(args.historical.resolve()),
              collect_release(args.compatible.resolve()), args.evidence_dir.resolve(), certificate_files, details,
              selected_route=args.route)


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
