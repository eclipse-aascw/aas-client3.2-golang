// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package submodel_test

import (
	"context"
	"io"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/internal/effecttest"
	"github.com/eclipse-aascw/aas-client3.2-golang/testingclient/sequential/submodel"
)

func TestSubmodelEffects(t *testing.T) {
	effecttest.Run(t, effecttest.API{
		PutSubmodel:            submodel.PutSubmodel,
		PatchSubmodel:          submodel.PatchSubmodel,
		PatchSubmodelMetadata:  submodel.PatchSubmodelMetadata,
		PatchSubmodelValueOnly: submodel.PatchSubmodelValueOnly,
		PostElement:            submodel.PostSubmodelElement,
		PostElementByPath:      submodel.PostSubmodelElementByPath,
		PutElement:             submodel.PutSubmodelElementByPath,
		PatchElement:           submodel.PatchSubmodelElementByPath,
		DeleteElement:          submodel.DeleteSubmodelElementByPath,
		PatchElementMetadata:   submodel.PatchSubmodelElementByPathMetadata,
		PatchElementValueOnly:  submodel.PatchSubmodelElementByPathValueOnly,
		PutFile: func(ctx context.Context, s client.Server, path string, content io.ReadSeeker) error {
			return submodel.PutFileByPath(ctx, s, path, content, nil)
		},
		DeleteFile: submodel.DeleteFileByPath,
		GetOperationAsyncResult: func(ctx context.Context, s client.Server, path string, handleID string) error {
			_, err := submodel.GetOperationAsyncResult(ctx, s, path, handleID)
			return err
		},
	})
}
