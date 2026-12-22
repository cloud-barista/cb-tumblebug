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

// Package model is to handle object of CB-Tumblebug
package model

// K8sNodeTaint is a Kubernetes node taint kept in the CSP node group configuration.
type K8sNodeTaint struct {
	Key   string `json:"key" example:"dedicated"`
	Value string `json:"value,omitempty" example:"batch"`
	// Effect is NoSchedule, PreferNoSchedule or NoExecute
	Effect string `json:"effect" example:"NoSchedule" enums:"NoSchedule,PreferNoSchedule,NoExecute"`
}

// K8sNodeGroupLabelReq replaces the node labels and taints a K8sNodeGroup gives its nodes.
// A field left out keeps its current value; an empty map or list removes all of them.
type K8sNodeGroupLabelReq struct {
	Labels map[string]string `json:"labels,omitempty" example:"workload:batch"`
	Taints []K8sNodeTaint    `json:"taints,omitempty"`
}

// K8sNodeGroupLabelInfo is the node labels and taints a K8sNodeGroup gives its nodes.
// They are kept in the CSP node group configuration, so nodes that replace or add to the group get them too.
// Labels and taints the CSP or CB-Spider manages are not shown and are never changed.
type K8sNodeGroupLabelInfo struct {
	K8sClusterId     string            `json:"k8sClusterId" example:"k8scluster01"`
	K8sNodeGroupName string            `json:"k8sNodeGroupName" example:"ng01"`
	Labels           map[string]string `json:"labels"`
	Taints           []K8sNodeTaint    `json:"taints"`
	// ApplyScope is AllNodes (running nodes are updated too) or NewNodes (only nodes created after a change get it, e.g., NHN)
	ApplyScope string `json:"applyScope" example:"AllNodes" enums:"AllNodes,NewNodes"`
	// TaintsSupported is false when the CSP API cannot set taints on this node group
	TaintsSupported bool       `json:"taintsSupported" example:"true"`
	KeyValueList    []KeyValue `json:"keyValueList,omitempty"`
}

// SpiderNodeTaint is a node taint of CB-Spider
type SpiderNodeTaint struct {
	Key    string `json:"Key"`
	Value  string `json:"Value,omitempty"`
	Effect string `json:"Effect"`
}

// SpiderNodeGroupLabelInfo is the CB-Spider response of 'GET|PUT /cluster/{Name}/nodegroup/{NodeGroupName}/labels'
type SpiderNodeGroupLabelInfo struct {
	Labels          []KeyValue        `json:"Labels"`
	Taints          []SpiderNodeTaint `json:"Taints"`
	ApplyScope      string            `json:"ApplyScope"`
	TaintsSupported bool              `json:"TaintsSupported"`
	KeyValueList    []KeyValue        `json:"KeyValueList,omitempty"`
}

// SpiderNodeGroupLabelSetReqInfo is the labels and taints of a CB-Spider set request
type SpiderNodeGroupLabelSetReqInfo struct {
	Labels []KeyValue        `json:"Labels"`
	Taints []SpiderNodeTaint `json:"Taints"`
}

// SpiderNodeGroupLabelSetReq is the CB-Spider request of 'PUT /cluster/{Name}/nodegroup/{NodeGroupName}/labels'
type SpiderNodeGroupLabelSetReq struct {
	ConnectionName string                         `json:"ConnectionName"`
	ReqInfo        SpiderNodeGroupLabelSetReqInfo `json:"ReqInfo"`
}
