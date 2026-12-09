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
	"fmt"
	"net/http"

	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/core/resource"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
)

// RestRecommendK8sNodeCount godoc
// @ID RecommendK8sNodeCount
// @Summary Recommend the node count of K8sClusters for a workload demand
// @Description Compute how many nodes each K8sCluster needs so that a workload demand fits, at the least node cost.
// @Description The capacity of a node is what pods can request on it. CB-Tumblebug does not connect to the clusters, so the caller
// @Description gives it in nodeCapacity: for each cluster, every node of its node group as `kubectl describe node` shows it
// @Description (Allocatable cpu/memory, and the cpu/memory Requests under "Allocated resources"), read before the workload is deployed.
// @Description The smallest node requests are taken as the system pods on every node (DaemonSet, static pods) and the rest as
// @Description those that run once per cluster (e.g., CoreDNS); with one node given, all of them are counted on every node (a warning tells so).
// @Description The price is the spec price. A cluster whose node group or spec cannot be found is left out with a reason.
// @Description Only one node group per cluster is sized: the one with the most nodes.
// @Description
// @Description Nothing is stored and no cluster is changed. Apply the recommended sizes with the node group autoscaleSize API
// @Description (PUT /ns/{nsId}/k8sCluster/{k8sClusterId}/k8sNodeGroup/{k8sNodeGroupName}/autoscaleSize); the replicas are
// @Description divided at run time by the multi-cluster scheduler (e.g., Karmada dynamicWeight) from the nodes that exist.
// @Description
// @Description When the CSP runs a node autoscaler for the node group (autoscaler: builtin, from the CB-Spider autoscaler API and the
// @Description node group setting), the planned node count becomes the minimum and the autoscaler may grow the node group up to
// @Description maxNodesPerCluster; otherwise (none) the node group is held at the planned count.
// @Tags [Kubernetes] Cluster Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(default)
// @Param recommendK8sNodeCountReq body model.RecommendK8sNodeCountReq true "Clusters that may take replicas and the demand"
// @Param x-request-id header string false "Custom request ID for tracking"
// @Success 200 {object} model.RecommendK8sNodeCountResult
// @Failure 400 {object} model.SimpleMsg
// @Failure 422 {object} model.SimpleMsg "No listed K8sCluster can be sized"
// @Failure 500 {object} model.SimpleMsg
// @Router /ns/{nsId}/k8sClusterRecommendNodeCount [post]
func RestRecommendK8sNodeCount(c echo.Context) error {
	req := &model.RecommendK8sNodeCountReq{}
	if err := c.Bind(req); err != nil {
		return clientManager.EndRequestWithLogAndStatus(c, fmt.Errorf("invalid request body: %w", err), nil, http.StatusBadRequest)
	}
	res, err := resource.RecommendK8sNodeCount(c.Param("nsId"), req)
	if err != nil {
		code := resource.K8sNodeCountErrorCode(err)
		log.Warn().Err(err).Int("status", code).Msg("")
		return clientManager.EndRequestWithLogAndStatus(c, err, nil, code)
	}
	return clientManager.EndRequestWithLog(c, nil, res)
}
