/*
Copyright 2026 The pdfcpu Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cli

import (
	"context"

	"github.com/pdfcpu/pdfcpu/internal/contextutil"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func removeSignatures(c context.Context, cmd *Command) ([]string, error) {
	if err := contextutil.Check(c); err != nil {
		return nil, err
	}
	inFile, err := validatedCommandInFile(cmd, "remove signatures")
	if err != nil {
		return nil, err
	}
	outFile := optionalCommandString(cmd.OutFile)
	reportCommandOutputPath(cmd)

	if inFile != "-" && outFile != "-" {
		return nil, api.RemoveSignaturesFile(c, inFile, outFile, cmd.Conf)
	}

	rs, w, finalize, err := streamInOutForOperation(c, cmd.Conf, inFile, outFile, "remove signatures")
	if err != nil {
		return nil, err
	}
	return nil, finalize(api.RemoveSignatures(c, rs, w, cmd.Conf))
}
