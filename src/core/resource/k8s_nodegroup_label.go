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

package resource

// Node labels and taints of a K8sNodeGroup, through CB-Spider
// 'GET|PUT /cluster/{Name}/nodegroup/{NodeGroupName}/labels'.
// They are set in the CSP node group configuration (not on Node objects), so nodes that the CSP
// adds or replaces later get them too. Errors use K8sStorageError (an error with an HTTP status).

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
)

// k8sNodeGroupLabelSpiderAPI is the subset of CB-Spider REST used by the node group label APIs.
type k8sNodeGroupLabelSpiderAPI interface {
	GetNodeGroupLabels(cspClusterName, nodeGroupName, connectionName string) (model.SpiderNodeGroupLabelInfo, error)
	SetNodeGroupLabels(cspClusterName, nodeGroupName, connectionName string, req model.SpiderNodeGroupLabelSetReqInfo) (model.SpiderNodeGroupLabelInfo, error)
}

// k8sNodeGroupLabelSpider is the CB-Spider client used by the node group label APIs (replaced by a fake in tests).
var k8sNodeGroupLabelSpider k8sNodeGroupLabelSpiderAPI = spiderK8sNodeGroupLabelClient{}

type spiderK8sNodeGroupLabelClient struct{}

func spiderNodeGroupLabelURL(cspClusterName, nodeGroupName string) string {
	return fmt.Sprintf("%s/cluster/%s/nodegroup/%s/labels", model.SpiderRestUrl, url.PathEscape(cspClusterName), url.PathEscape(nodeGroupName))
}

func (spiderK8sNodeGroupLabelClient) GetNodeGroupLabels(cspClusterName, nodeGroupName, connectionName string) (model.SpiderNodeGroupLabelInfo, error) {
	u := spiderNodeGroupLabelURL(cspClusterName, nodeGroupName) + "?ConnectionName=" + url.QueryEscape(connectionName)
	var res model.SpiderNodeGroupLabelInfo
	err := spiderCall("GET", u, clientManager.NoBody, false, &res, 2*time.Minute)
	return res, err
}

func (spiderK8sNodeGroupLabelClient) SetNodeGroupLabels(cspClusterName, nodeGroupName, connectionName string, req model.SpiderNodeGroupLabelSetReqInfo) (model.SpiderNodeGroupLabelInfo, error) {
	body := model.SpiderNodeGroupLabelSetReq{ConnectionName: connectionName, ReqInfo: req}
	var res model.SpiderNodeGroupLabelInfo
	// The CSP applies the change with a node group update (minutes on AKS and GKE).
	err := spiderCall("PUT", spiderNodeGroupLabelURL(cspClusterName, nodeGroupName), body, true, &res, 30*time.Minute)
	return res, err
}

var (
	k8sLabelNameRegex   = regexp.MustCompile(`^[A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?$`)
	k8sLabelPrefixRegex = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$`)
	k8sLabelValueRegex  = regexp.MustCompile(`^([A-Za-z0-9]([-A-Za-z0-9_.]{0,61}[A-Za-z0-9])?)?$`)
)

var k8sTaintEffects = map[string]bool{"NoSchedule": true, "PreferNoSchedule": true, "NoExecute": true}

// validateK8sLabelKey checks a Kubernetes qualified name ([prefix/]name) and refuses the
// kubernetes.io and k8s.io prefixes, which belong to Kubernetes and the CSPs.
func validateK8sLabelKey(what, key string) error {
	name := key
	if i := strings.LastIndex(key, "/"); i >= 0 {
		prefix := key[:i]
		name = key[i+1:]
		if len(prefix) == 0 || len(prefix) > 253 || !k8sLabelPrefixRegex.MatchString(prefix) {
			return newK8sStorageError(http.StatusBadRequest, "%s key(%s) has an invalid prefix", what, key)
		}
		for _, reserved := range []string{"kubernetes.io", "k8s.io"} {
			if prefix == reserved || strings.HasSuffix(prefix, "."+reserved) {
				return newK8sStorageError(http.StatusBadRequest, "%s key(%s) uses the reserved prefix %s", what, key, reserved)
			}
		}
	}
	if !k8sLabelNameRegex.MatchString(name) {
		return newK8sStorageError(http.StatusBadRequest, "%s key(%s) must be 63 characters or less, start and end with an alphanumeric character, and contain only alphanumerics, '-', '_' or '.'", what, key)
	}
	return nil
}

// ValidateK8sNodeGroupLabelReq checks the request against the Kubernetes rules every CSP follows.
func ValidateK8sNodeGroupLabelReq(req *model.K8sNodeGroupLabelReq) error {
	if req == nil || (req.Labels == nil && req.Taints == nil) {
		return newK8sStorageError(http.StatusBadRequest, "give labels, taints or both (an empty one removes all)")
	}
	for k, v := range req.Labels {
		if err := validateK8sLabelKey("label", k); err != nil {
			return err
		}
		if !k8sLabelValueRegex.MatchString(v) {
			return newK8sStorageError(http.StatusBadRequest, "label value(%s) of key(%s) must be 63 characters or less, start and end with an alphanumeric character, and contain only alphanumerics, '-', '_' or '.'", v, k)
		}
	}
	seen := map[string]bool{}
	for _, t := range req.Taints {
		if err := validateK8sLabelKey("taint", t.Key); err != nil {
			return err
		}
		if !k8sLabelValueRegex.MatchString(t.Value) {
			return newK8sStorageError(http.StatusBadRequest, "taint value(%s) of key(%s) is invalid", t.Value, t.Key)
		}
		if !k8sTaintEffects[t.Effect] {
			return newK8sStorageError(http.StatusBadRequest, "taint effect(%s) of key(%s) must be NoSchedule, PreferNoSchedule or NoExecute", t.Effect, t.Key)
		}
		id := t.Key + ":" + t.Effect
		if seen[id] {
			return newK8sStorageError(http.StatusBadRequest, "taint key(%s) with effect(%s) is given twice", t.Key, t.Effect)
		}
		seen[id] = true
	}
	return nil
}

func toK8sNodeGroupLabelInfo(k8sClusterId, nodeGroupName string, s model.SpiderNodeGroupLabelInfo) *model.K8sNodeGroupLabelInfo {
	res := &model.K8sNodeGroupLabelInfo{
		K8sClusterId:     k8sClusterId,
		K8sNodeGroupName: nodeGroupName,
		Labels:           map[string]string{},
		Taints:           []model.K8sNodeTaint{},
		ApplyScope:       s.ApplyScope,
		TaintsSupported:  s.TaintsSupported,
		KeyValueList:     s.KeyValueList,
	}
	for _, kv := range s.Labels {
		res.Labels[kv.Key] = kv.Value
	}
	for _, t := range s.Taints {
		res.Taints = append(res.Taints, model.K8sNodeTaint(t))
	}
	return res
}

// toSpiderNodeGroupLabelSetReq builds the full set for CB-Spider: a field the request leaves out keeps the current value.
func toSpiderNodeGroupLabelSetReq(req *model.K8sNodeGroupLabelReq, current *model.K8sNodeGroupLabelInfo) model.SpiderNodeGroupLabelSetReqInfo {
	labels := req.Labels
	if labels == nil {
		labels = current.Labels
	}
	taints := req.Taints
	if taints == nil {
		taints = current.Taints
	}
	out := model.SpiderNodeGroupLabelSetReqInfo{Labels: []model.KeyValue{}, Taints: []model.SpiderNodeTaint{}}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out.Labels = append(out.Labels, model.KeyValue{Key: k, Value: labels[k]})
	}
	for _, t := range taints {
		out.Taints = append(out.Taints, model.SpiderNodeTaint(t))
	}
	return out
}

// loadK8sNodeGroupForLabels finds the cluster and its node group (404 when absent, 409 while provisioning).
func loadK8sNodeGroupForLabels(nsId, k8sClusterId, nodeGroupName string) (*model.K8sClusterInfo, error) {
	info, err := loadK8sClusterForStorage(nsId, k8sClusterId)
	if err != nil {
		return nil, err
	}
	if err := requireK8sClusterAtSpider(info); err != nil {
		return nil, err
	}
	for i := range info.K8sNodeGroupList {
		if info.K8sNodeGroupList[i].Name == nodeGroupName {
			return info, nil
		}
	}
	return nil, newK8sStorageError(http.StatusNotFound, "K8sNodeGroup(%s) not found in K8sCluster(%s)", nodeGroupName, k8sClusterId)
}

// GetK8sNodeGroupLabels returns the node labels and taints a K8sNodeGroup gives its nodes.
func GetK8sNodeGroupLabels(nsId, k8sClusterId, nodeGroupName string) (*model.K8sNodeGroupLabelInfo, error) {
	info, err := loadK8sNodeGroupForLabels(nsId, k8sClusterId, nodeGroupName)
	if err != nil {
		return nil, err
	}
	res, err := k8sNodeGroupLabelSpider.GetNodeGroupLabels(info.CspResourceName, nodeGroupName, info.ConnectionName)
	if err != nil {
		return nil, spiderK8sStorageError(err, "failed to get the labels of K8sNodeGroup(%s) of K8sCluster(%s) from CB-Spider", nodeGroupName, k8sClusterId)
	}
	return toK8sNodeGroupLabelInfo(k8sClusterId, nodeGroupName, res), nil
}

// SetK8sNodeGroupLabels replaces the node labels, the taints or both of a K8sNodeGroup and returns the result.
// Taints on a node group whose CSP cannot set them are rejected (422) before anything is changed.
func SetK8sNodeGroupLabels(nsId, k8sClusterId, nodeGroupName string, req *model.K8sNodeGroupLabelReq) (*model.K8sNodeGroupLabelInfo, error) {
	if err := ValidateK8sNodeGroupLabelReq(req); err != nil {
		return nil, err
	}
	info, err := loadK8sNodeGroupForLabels(nsId, k8sClusterId, nodeGroupName)
	if err != nil {
		return nil, err
	}
	if info.Status != model.K8sClusterActive {
		return nil, newK8sStorageError(http.StatusConflict, "K8sCluster(%s) must be Active to change node group labels (status: %s)", k8sClusterId, info.Status)
	}
	current, err := GetK8sNodeGroupLabels(nsId, k8sClusterId, nodeGroupName)
	if err != nil {
		return nil, err
	}
	if len(req.Taints) > 0 && !current.TaintsSupported {
		return nil, newK8sStorageError(http.StatusUnprocessableEntity, "the CSP of K8sCluster(%s) cannot set taints on a node group", k8sClusterId)
	}
	res, err := k8sNodeGroupLabelSpider.SetNodeGroupLabels(info.CspResourceName, nodeGroupName, info.ConnectionName, toSpiderNodeGroupLabelSetReq(req, current))
	if err != nil {
		return nil, spiderK8sStorageError(err, "failed to set the labels of K8sNodeGroup(%s) of K8sCluster(%s) through CB-Spider", nodeGroupName, k8sClusterId)
	}
	return toK8sNodeGroupLabelInfo(k8sClusterId, nodeGroupName, res), nil
}
