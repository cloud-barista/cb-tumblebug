/*
Copyright 2019 The Cloud-Barista Authors.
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

// Package resource is to handle REST API for resource
package resource

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/common/apierr"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/core/reconcile"
	"github.com/cloud-barista/cb-tumblebug/src/core/resource"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
)

// RestPostVNet godoc
// @ID PostVNet
// @Summary Create VNet
// @Description Create a new VNet
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param vNetReq body model.VNetReq false "Details for an VNet object"
// @Success 201 {object} model.VNetInfo "Created"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 409 {object} model.SimpleMsg "Conflict"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet [post]
func RestPostVNet(c echo.Context) error {
	ctx := c.Request().Context()

	// [Input]
	nsId := c.Param("nsId")
	err := common.CheckString(nsId)
	if err != nil {
		errMsg := fmt.Errorf("invalid nsId (%s)", nsId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	// Create vNet
	// [Input] Bind the request body
	reqt := &model.VNetReq{}
	if err := c.Bind(reqt); err != nil {
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: err.Error()})
	}

	// [Validation] Validate the request
	err = resource.ValidateVNetReq(reqt)
	if err != nil {
		log.Error().Err(err).Msg("")
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: err.Error()})
	}

	// [Process] Create new vNet
	resp, err := resource.CreateVNet(ctx, nsId, reqt)
	if err != nil {
		log.Error().Err(err).Msg("")
		if errors.Is(err, resource.ErrTombstoneNameConflict) {
			return c.JSON(http.StatusConflict, model.SimpleMsg{Message: err.Error()})
		}
		return c.JSON(apierr.Code(err), model.SimpleMsg{Message: err.Error()})
	}

	// [Output] Return the created vNet info
	return c.JSON(http.StatusCreated, resp)
}

/*
	function RestPutVNet not yet implemented

// RestPutVNet godoc
// @ID PutVNet
// @Summary Update VNet
// @Description Update VNet
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param vNetInfo body model.VNetInfo true "Details for an VNet object"
// @Success 200 {object} model.VNetInfo "OK"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet/{vNetId} [put]
*/
// func RestPutVNet(c echo.Context) error {
// 	//nsId := c.Param("nsId")

// 	return nil
// }

// RestGetVNet godoc
// @ID GetVNet
// @Summary Get VNet
// @Description Get VNet
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param vNetId path string true "VNet ID"
// @Success 200 {object} model.VNetInfo "OK"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet/{vNetId} [get]
func RestGetVNet(c echo.Context) error {
	// [Input]
	// nsId and vNetId will be checked inside of the DeleteVNet function
	nsId := c.Param("nsId")
	if err := common.CheckString(nsId); err != nil {
		errMsg := fmt.Errorf("invalid nsId (%s)", nsId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	vNetId := c.Param("vNetId")
	if err := common.CheckString(vNetId); err != nil {
		errMsg := fmt.Errorf("invalid vNetId (%s)", vNetId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	// [Process]
	resp, err := resource.GetVNet(nsId, vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return c.JSON(apierr.Code(err), model.SimpleMsg{Message: err.Error()})
	}

	// [Output]
	return c.JSON(http.StatusOK, resp)
}

// Response structure for RestGetAllVNet
type RestGetAllVNetResponse struct {
	VNet []model.VNetInfo `json:"vNet"`
}

// RestGetAllVNet godoc
// @ID GetAllVNet
// @Summary List all VNets or VNets' ID
// @Description List all VNets or VNets' ID
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param option query string false "Option" Enums(id)
// @Param filterKey query string false "Field key for filtering (ex: cspResourceName)"
// @Param filterVal query string false "Field value for filtering (ex: default-alibaba-ap-northeast-1-vpc)"
// @Success 200 {object} JSONResult{[DEFAULT]=RestGetAllVNetResponse,[ID]=model.IdList} "Different return structures by the given option param"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet [get]
func RestGetAllVNet(c echo.Context) error {
	// This is a dummy function for Swagger.
	return nil
}

// RestDelVNet godoc
// @ID DelVNet
// @Summary Delete VNet (supporting actions: withsubnet, force)
// @Description Delete VNet
// @Description ---
// @Description **action options:**
// @Description
// @Description **withsubnets** – Delete the VNet together with all its subnets in a single call.
// @Description
// @Description **force** – Force-delete the VNet and its subnets on CSP (passes `?force=true` to Spider).
// @Description Use this when normal deletion fails due to CSP-side constraints (e.g., resource in use).
// @Description (e.g., `DELETE /ns/{nsId}/resources/vNet/{vNetId}?action=force`)
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param vNetId path string true "VNet ID"
// @Param action query string false "Action" Enums(withsubnets,force)
// @Success 200 {object} model.SimpleMsg "OK"
// @Success 202 {object} model.SimpleMsg "Accepted"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 409 {object} model.SimpleMsg "Conflict"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet/{vNetId} [delete]
func RestDelVNet(c echo.Context) error {
	// [Input]
	// nsId and vNetId will be checked inside of the DeleteVNet function
	nsId := c.Param("nsId")
	if err := common.CheckString(nsId); err != nil {
		errMsg := fmt.Errorf("invalid nsId (%s)", nsId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	vNetId := c.Param("vNetId")
	if err := common.CheckString(vNetId); err != nil {
		errMsg := fmt.Errorf("invalid vNetId (%s)", vNetId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	actionParam := c.QueryParam("action")
	action, valid := resource.ParseNetworkAction(actionParam)
	if !valid {
		errMsg := fmt.Errorf("invalid action (%s)", action)
		log.Warn().Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})

	}

	var resp model.SimpleMsg
	var err error

	switch action {
	case resource.ActionNone, resource.ActionWithSubnets, resource.ActionForce:
		// [Process]
		resp, err = resource.DeleteVNet(nsId, vNetId, action.String())
		if err != nil {
			log.Error().Err(err).Msg("")
			if errors.Is(err, resource.ErrDeletionInProgress) {
				return c.JSON(http.StatusAccepted, model.SimpleMsg{Message: err.Error()})
			}

			// Trigger Self-healing upon deletion failure
			log.Warn().Msgf("DeleteVNet failed. Triggering Reconcile: %s", vNetId)
			manager := reconcile.GetManager()
			if _, recErr := manager.RunReconcile(c.Request().Context(), nsId, model.StrVNet, vNetId, nil); recErr != nil {
				log.Warn().Err(recErr).Msgf("auto-reconcile failed for VNet: %s", vNetId)
			}

			if errors.Is(err, resource.ErrDeletionUnconfirmed) {
				return c.JSON(http.StatusConflict, model.SimpleMsg{Message: err.Error()})
			}
			return c.JSON(apierr.Code(err), model.SimpleMsg{Message: err.Error()})
		}
	default:
		errMsg := fmt.Errorf("invalid action (%s)", action)
		log.Warn().Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	// [Output]
	return c.JSON(http.StatusOK, resp)
}

// RestRestoreVNet godoc
// @ID RestoreVNet
// @Summary Restore VNet
// @Description Cancel a pending deletion and return the VNet to Available. Allowed only while the CSP resource still exists.
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param vNetId path string true "VNet ID"
// @Success 200 {object} model.SimpleMsg
// @Failure 400 {object} model.SimpleMsg
// @Failure 409 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet/{vNetId}/restore [put]
func RestRestoreVNet(c echo.Context) error {
	// This is a dummy function for Swagger.
	return nil
}

// RestDelAllVNet godoc
// @ID DelAllVNet
// @Summary Delete all VNets
// @Description Delete all VNets
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param match query string false "Delete resources containing matched ID-substring only" default()
// @Success 200 {object} model.ResourceDeleteResults "OK"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet [delete]
func RestDelAllVNet(c echo.Context) error {
	// This is a dummy function for Swagger.
	return nil
}

// RestPostRegisterVNet godoc
// @ID PostRegisterVNet
// @Summary Register VNet (created in CSP)
// @Description Register the VNet, which was created in CSP
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param vNetRegisterReq body model.RegisterVNetReq true "Inforamation required to register the VNet created externally"
// @Success 201 {object} model.VNetInfo "Created"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 409 {object} model.SimpleMsg "Conflict"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/registerCspResource/vNet [post]
func RestPostRegisterVNet(c echo.Context) error {
	ctx := c.Request().Context()

	// [Input]
	nsId := c.Param("nsId")
	err := common.CheckString(nsId)
	if err != nil {
		errMsg := fmt.Errorf("invalid nsId (%s)", nsId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	// action := c.QueryParam("action")
	// if action == "" {
	// 	// Error
	// 	return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: "action is required"})
	// } else if action != "" && action != "register" {
	// 	// Error
	// 	return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: "action '" + action + "' not supported"})
	// }

	// Register vNet if the action is 'register'
	// [Input] Bind the request body
	reqt := &model.RegisterVNetReq{}
	if err := c.Bind(reqt); err != nil {
		log.Warn().Err(err).Msg("")
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: err.Error()})
	}

	// [Process] Register the VNet created externally
	resp, err := resource.RegisterVNet(ctx, nsId, reqt)
	if err != nil {
		log.Error().Err(err).Msg("")
		if errors.Is(err, resource.ErrTombstoneNameConflict) {
			return c.JSON(http.StatusConflict, model.SimpleMsg{Message: err.Error()})
		}
		return c.JSON(apierr.Code(err), model.SimpleMsg{Message: err.Error()})
	}

	// [Output] Return the registered vNet info
	return c.JSON(http.StatusCreated, resp)
}

// RestDeleteDeregisterVNet godoc
// @ID DeleteDeregisterVNet
// @Summary Deregister VNet (created in CSP)
// @Description Deregister the VNet, which was created in CSP
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param vNetId path string true "VNet ID"
// @Param withSubnets query string false "Delete subnets as well" Enums(true,false)
// @Success 200 {object} model.VNetInfo "OK"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/deregisterResource/vNet/{vNetId} [delete]
func RestDeleteDeregisterVNet(c echo.Context) error {

	// [Input]
	nsId := c.Param("nsId")
	err := common.CheckString(nsId)
	if err != nil {
		errMsg := fmt.Errorf("invalid nsId (%s)", nsId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	vNetId := c.Param("vNetId")
	err = common.CheckString(vNetId)
	if err != nil {
		errMsg := fmt.Errorf("invalid vNetId (%s)", vNetId)
		log.Warn().Err(err).Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}

	withSubnets := c.QueryParam("withSubnets")
	if withSubnets != "" && withSubnets != "true" && withSubnets != "false" {
		errMsg := fmt.Errorf("invalid option, withSubnets (%s)", withSubnets)
		log.Warn().Msg(errMsg.Error())
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
	}
	if withSubnets == "" {
		withSubnets = "false"
	}

	// [Process] Deregister the VNet created externally
	resp, err := resource.DeregisterVNet(nsId, vNetId, withSubnets)
	if err != nil {
		log.Error().Err(err).Msg("")
		return c.JSON(apierr.Code(err), model.SimpleMsg{Message: err.Error()})
	}

	// [Output] Return the deregistered result
	return c.JSON(http.StatusOK, resp)
}

// RestReconcileAllVNets godoc
// @ID ReconcileAllVNets
// @Summary Reconcile all VNets in namespace
// @Description Reconcile all VNets and their subnets in the namespace by comparing TB metadata with CSP state. TB metadata is the source of truth; only TB-registered resources are reconciled.
// @Description
// @Description ⚠️ **PERFORMANCE NOTE**: Reconciliation may take 1-2 minutes per cloud connection due to CSP API response time. Plan accordingly for namespaces with multiple cloud connections.
// @Tags [Infra Resource] Network Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param maxConcurrent query int false "Maximum concurrent reconciliation operations (1-20)" default(5) minimum(1) maximum(20)
// @Success 200 {object} model.ResourceReconcileResults "Reconciliation results"
// @Failure 400 {object} model.SimpleMsg "Bad Request"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet/reconcile [put]
func RestReconcileAllVNets(c echo.Context) error {
	ctx := c.Request().Context()
	nsId := c.Param("nsId")

	// Parse maxConcurrent parameter
	maxConcurrent := 5
	if mc := c.QueryParam("maxConcurrent"); mc != "" {
		parsed, err := strconv.Atoi(mc)
		if err != nil || parsed <= 0 || parsed > 20 {
			errMsg := fmt.Errorf("invalid maxConcurrent value: %s (must be 1-20)", mc)
			log.Warn().Msg(errMsg.Error())
			return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: errMsg.Error()})
		}
		maxConcurrent = parsed
	}

	// Run batch reconciliation
	manager := reconcile.GetManager()
	results, err := manager.RunReconcileAll(ctx, nsId, model.StrVNet, maxConcurrent)

	if err != nil {
		log.Error().Err(err).Msgf("ReconcileAll failed for namespace: %s", nsId)
		return c.JSON(apierr.Code(err), model.SimpleMsg{Message: err.Error()})
	}

	log.Info().Msgf("ReconcileAll VNets completed for namespace %s: total=%d, success=%d, failed=%d",
		nsId, results.Total, results.SuccessCount, results.FailedCount)

	return c.JSON(http.StatusOK, results)
}

// RestPruneVNets godoc
// @ID PruneVNets
// @Summary Prune orphaned vNet metadata in a namespace
// @Description Purges Tumblebug metadata for vNet resources diagnosed as missing on CSP.
// @Tags [Infra Resource] Network Management
// @Accept json
// @Produce json
// @Param nsId path string true "Namespace ID" default(default)
// @Success 200 {object} model.ResourcePruneResults "OK"
// @Failure 400 {object} model.SimpleMsg "Bad Request"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet/reconcile/prune [post]
func RestPruneVNets(c echo.Context) error {
	nsId := c.Param("nsId")
	if nsId == "" {
		err := fmt.Errorf("nsId is required")
		log.Warn().Err(err).Msg("")
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: err.Error()})
	}

	result, err := resource.PruneVNets(nsId)
	if err != nil {
		log.Error().Err(err).Msg("Failed to prune VNets")
		return c.JSON(http.StatusInternalServerError, model.SimpleMsg{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

// RestReconcileVNet godoc
// @ID ReconcileVNet
// @Summary Reconcile a single vNet resource
// @Description Compares Tumblebug metadata for a specific vNet resource with actual CSP status via Spider.
// @Tags [Infra Resource] Network Management
// @Accept json
// @Produce json
// @Param nsId path string true "Namespace ID" default(default)
// @Param vNetId path string true "vNet ID" default(vnet01)
// @Success 200 {object} model.SimpleMsg "OK"
// @Failure 400 {object} model.SimpleMsg "Bad Request"
// @Failure 404 {object} model.SimpleMsg "Not Found"
// @Failure 500 {object} model.SimpleMsg "Internal Server Error"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/vNet/{vNetId}/reconcile [put]
func RestReconcileVNet(c echo.Context) error {
	nsId := c.Param("nsId")
	if nsId == "" {
		err := fmt.Errorf("nsId is required")
		log.Warn().Err(err).Msg("")
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: err.Error()})
	}

	vNetId := c.Param("vNetId")
	if vNetId == "" {
		err := fmt.Errorf("vNetId is required")
		log.Warn().Err(err).Msg("")
		return c.JSON(http.StatusBadRequest, model.SimpleMsg{Message: err.Error()})
	}

	result, err := reconcile.GetManager().RunReconcile(c.Request().Context(), nsId, model.StrVNet, vNetId, nil)
	if err != nil {
		log.Error().Err(err).Msgf("Failed to reconcile vNet (%s)", vNetId)
		return c.JSON(http.StatusInternalServerError, model.SimpleMsg{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}
