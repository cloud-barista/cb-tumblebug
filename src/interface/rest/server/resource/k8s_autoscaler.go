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
	"net/http"

	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/core/resource"
	"github.com/labstack/echo/v4"
)

// RestGetK8sClusterAutoscaler godoc
// @ID GetK8sClusterAutoscaler
// @Summary Get the node autoscaler settings of a K8sCluster
// @Description Get what scales the nodes of a K8sCluster (mechanism: BuiltIn, Addon or None), where its settings apply (scope: Cluster or NodeGroup),
// @Description its scale-down settings, and per setting what the CSP allows (support: ReadWrite, ReadOnly, WriteOnly or NotSupported).
// @Description 422 when the CSP driver of CB-Spider does not offer this function.
// @Tags [Kubernetes] Cluster Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param k8sClusterId path string true "K8sCluster ID" default(k8scluster01)
// @Success 200 {object} model.K8sClusterAutoscalerInfo
// @Failure 404 {object} model.SimpleMsg
// @Failure 409 {object} model.SimpleMsg
// @Failure 422 {object} model.SimpleMsg
// @Failure 502 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Router /ns/{nsId}/k8sCluster/{k8sClusterId}/autoscaler [get]
func RestGetK8sClusterAutoscaler(c echo.Context) error {
	res, err := resource.GetK8sClusterAutoscaler(c.Param("nsId"), c.Param("k8sClusterId"))
	if err != nil {
		return k8sStorageErrorResponse(c, err)
	}
	return clientManager.EndRequestWithLog(c, nil, res)
}

// RestPutK8sClusterAutoscaler godoc
// @ID PutK8sClusterAutoscaler
// @Summary Change the node autoscaler settings of a K8sCluster
// @Description Change the given scale-down settings of a K8sCluster's node autoscaler and leave the others as they are.
// @Description Settings that GET reports as ReadOnly or NotSupported are rejected (422) before anything is changed.
// @Description With scope NodeGroup (e.g., NHN), the change is applied to every node group whose autoscaler is enabled.
// @Description On Azure the change is a cluster update and takes a few minutes.
// @Tags [Kubernetes] Cluster Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param k8sClusterId path string true "K8sCluster ID" default(k8scluster01)
// @Param autoscalerReq body model.K8sClusterAutoscalerSettings true "Settings to change (at least one)"
// @Success 200 {object} model.K8sClusterAutoscalerInfo
// @Failure 400 {object} model.SimpleMsg
// @Failure 404 {object} model.SimpleMsg
// @Failure 409 {object} model.SimpleMsg
// @Failure 422 {object} model.SimpleMsg
// @Failure 502 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Router /ns/{nsId}/k8sCluster/{k8sClusterId}/autoscaler [put]
func RestPutK8sClusterAutoscaler(c echo.Context) error {
	req := &model.K8sClusterAutoscalerSettings{}
	if err := c.Bind(req); err != nil {
		return clientManager.EndRequestWithLogAndStatus(c, err, nil, http.StatusBadRequest)
	}
	res, err := resource.SetK8sClusterAutoscaler(c.Param("nsId"), c.Param("k8sClusterId"), req)
	if err != nil {
		return k8sStorageErrorResponse(c, err)
	}
	return clientManager.EndRequestWithLog(c, nil, res)
}
