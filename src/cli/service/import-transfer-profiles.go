package service

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/awslabs/filemoverexpress/config"
	"github.com/awslabs/filemoverexpress/logger"
	"github.com/awslabs/filemoverexpress/types/configtypes"
	"github.com/awslabs/filemoverexpress/types/pbtypes/fme/v1"
)

const maxTransferProfileImportBytes = 1024 * 1024

func (*FileMoverServer) ImportTransferProfiles(
	_ context.Context,
	req *connect.Request[fmev1.ImportTransferProfilesRequest],
) (*connect.Response[fmev1.ImportTransferProfilesResponse], error) {
	cfg := config.LoadConfiguration()
	if !isLocalClient(req.Peer()) && !cfg.APIServer.Permissions.AllowUIConfiguration {
		return connect.NewResponse(&fmev1.ImportTransferProfilesResponse{
			Success: false,
			Message: strConfigurationDisabled,
		}), connect.NewError(connect.CodePermissionDenied, errors.New(strConfigurationDisabled))
	}
	if len(req.Msg.Contents) > maxTransferProfileImportBytes {
		return connect.NewResponse(&fmev1.ImportTransferProfilesResponse{
			Success: false,
			Message: strTransferProfileImportTooLarge,
		}), connect.NewError(connect.CodeInvalidArgument, errors.New(strTransferProfileImportTooLarge))
	}

	imported, err := config.ParseTransferProfileImport([]byte(req.Msg.Contents))
	if err != nil {
		return importTransferProfilesError(err)
	}

	names, conflicts, err := config.ImportTransferProfiles(
		imported,
		req.Msg.OverwriteProfiles,
		func(replaced map[string]configtypes.TransferProfile) {
			if err := invalidateReplacedOIDCProfiles(replaced, imported); err != nil {
				logger.Warn("failed to invalidate replaced OIDC profile session: %v", err)
			}
			cleanupOrphanedStaticCredentials(replaced, imported)
		},
	)
	if err != nil {
		return importTransferProfilesWriteError(err)
	}
	if len(conflicts) > 0 {
		return connect.NewResponse(&fmev1.ImportTransferProfilesResponse{
			Success:   false,
			Message:   strTransferProfileImportConflicts,
			Conflicts: conflicts,
		}), nil
	}
	return connect.NewResponse(&fmev1.ImportTransferProfilesResponse{
		Success:          true,
		Message:          strTransferProfilesImported,
		ImportedProfiles: names,
	}), nil
}

func importTransferProfilesError(err error) (*connect.Response[fmev1.ImportTransferProfilesResponse], error) {
	return connect.NewResponse(&fmev1.ImportTransferProfilesResponse{
		Success: false,
		Message: err.Error(),
	}), connect.NewError(connect.CodeInvalidArgument, err)
}

func importTransferProfilesWriteError(err error) (*connect.Response[fmev1.ImportTransferProfilesResponse], error) {
	return connect.NewResponse(&fmev1.ImportTransferProfilesResponse{
		Success: false,
		Message: strUnableToWriteConfig,
	}), connect.NewError(connect.CodeInternal, err)
}
