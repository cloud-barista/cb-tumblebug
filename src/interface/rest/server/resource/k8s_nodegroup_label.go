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

// RestGetK8sNodeGroupLabels godoc
// @ID GetK8sNodeGroupLabels
// @Summary Get the node labels and taints of a K8sNodeGroup
// @Description Get the Kubernetes node labels and taints that a K8sNodeGroup gives its nodes, as kept in the CSP node group configuration.
// @Description Labels and taints that the CSP or CB-Spider manages are not shown.
// @Description applyScope tells whether a change reaches running nodes (AllNodes) or only nodes created afterwards (NewNodes, e.g., NHN).
// @Description 422 when the CSP driver of CB-Spider does not offer this function.
// @Tags [Kubernetes] Cluster Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param k8sClusterId path string true "K8sCluster ID" default(k8scluster01)
// @Param k8sNodeGroupName path string true "K8sNodeGroup Name" default(k8snodegroup01)
// @Success 200 {object} model.K8sNodeGroupLabelInfo
// @Failure 404 {object} model.SimpleMsg
// @Failure 409 {object} model.SimpleMsg
// @Failure 422 {object} model.SimpleMsg
// @Failure 502 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Router /ns/{nsId}/k8sCluster/{k8sClusterId}/k8sNodeGroup/{k8sNodeGroupName}/labels [get]
func RestGetK8sNodeGroupLabels(c echo.Context) error {
	res, err := resource.GetK8sNodeGroupLabels(c.Param("nsId"), c.Param("k8sClusterId"), c.Param("k8sNodeGroupName"))
	if err != nil {
		return k8sStorageErrorResponse(c, err)
	}
	return clientManager.EndRequestWithLog(c, nil, res)
}

// RestPutK8sNodeGroupLabels godoc
// @ID PutK8sNodeGroupLabels
// @Summary Replace the node labels and taints of a K8sNodeGroup
// @Description Replace the Kubernetes node labels, the taints or both that a K8sNodeGroup gives its nodes, through the CSP node group API.
// @Description Unlike 'kubectl label', the setting stays when the CSP replaces or adds nodes (autoscaling, repair, upgrade).
// @Description A field left out keeps its current value; an empty map or list removes all of them. Labels and taints that the CSP or CB-Spider manages are kept.
// @Description Keys follow the Kubernetes rules and may not use the kubernetes.io or k8s.io prefix; taint effects are NoSchedule, PreferNoSchedule or NoExecute.
// @Description Taints on a node group whose CSP cannot set them (taintsSupported false) are rejected (422) before anything is changed.
// @Description The call returns after the CSP has applied the change (minutes on Azure and GCP).
// @Tags [Kubernetes] Cluster Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param k8sClusterId path string true "K8sCluster ID" default(k8scluster01)
// @Param k8sNodeGroupName path string true "K8sNodeGroup Name" default(k8snodegroup01)
// @Param labelReq body model.K8sNodeGroupLabelReq true "Labels, taints or both to set"
// @Success 200 {object} model.K8sNodeGroupLabelInfo
// @Failure 400 {object} model.SimpleMsg
// @Failure 404 {object} model.SimpleMsg
// @Failure 409 {object} model.SimpleMsg
// @Failure 422 {object} model.SimpleMsg
// @Failure 502 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Router /ns/{nsId}/k8sCluster/{k8sClusterId}/k8sNodeGroup/{k8sNodeGroupName}/labels [put]
func RestPutK8sNodeGroupLabels(c echo.Context) error {
	req := &model.K8sNodeGroupLabelReq{}
	if err := c.Bind(req); err != nil {
		return clientManager.EndRequestWithLogAndStatus(c, err, nil, http.StatusBadRequest)
	}
	res, err := resource.SetK8sNodeGroupLabels(c.Param("nsId"), c.Param("k8sClusterId"), c.Param("k8sNodeGroupName"), req)
	if err != nil {
		return k8sStorageErrorResponse(c, err)
	}
	return clientManager.EndRequestWithLog(c, nil, res)
}
