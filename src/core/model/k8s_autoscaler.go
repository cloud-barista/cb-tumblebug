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

// K8sClusterAutoscalerSettings are the scale-down settings common to the CSP node autoscalers.
// A field left out is unknown (in a response) or unchanged (in a request).
type K8sClusterAutoscalerSettings struct {
	// ScaleDownEnabled turns node scale-down on or off
	ScaleDownEnabled *bool `json:"scaleDownEnabled,omitempty" example:"true"`
	// ScaleDownUnneededMinutes is how long a node must be unneeded before it is removed (1-1440)
	ScaleDownUnneededMinutes *int `json:"scaleDownUnneededMinutes,omitempty" example:"10"`
	// ScaleDownUtilizationThreshold is the requested-resource share (0-1] below which a node may be removed
	ScaleDownUtilizationThreshold *float64 `json:"scaleDownUtilizationThreshold,omitempty" example:"0.5"`
	// ScaleDownDelayAfterAddMinutes is how long scale-down waits after a scale-up (1-1440)
	ScaleDownDelayAfterAddMinutes *int `json:"scaleDownDelayAfterAddMinutes,omitempty" example:"10"`
}

// K8sClusterAutoscalerSettingsSupport tells, per setting, what the CSP API allows:
// ReadWrite, ReadOnly, WriteOnly or NotSupported.
type K8sClusterAutoscalerSettingsSupport struct {
	ScaleDownEnabled              string `json:"scaleDownEnabled" example:"ReadWrite"`
	ScaleDownUnneededMinutes      string `json:"scaleDownUnneededMinutes" example:"ReadWrite"`
	ScaleDownUtilizationThreshold string `json:"scaleDownUtilizationThreshold" example:"ReadWrite"`
	ScaleDownDelayAfterAddMinutes string `json:"scaleDownDelayAfterAddMinutes" example:"ReadWrite"`
}

// K8sClusterAutoscalerInfo is the node autoscaler of a K8sCluster and its scale-down settings.
// Whether each node group autoscales and its size range stay in the node group (onAutoScaling, min/maxNodeSize).
type K8sClusterAutoscalerInfo struct {
	K8sClusterId string `json:"k8sClusterId" example:"k8scluster01"`
	// Mechanism is BuiltIn (run by the CSP), Addon (a CSP add-on in the cluster) or None (the user installs one)
	Mechanism string `json:"mechanism" example:"BuiltIn"`
	// Scope is Cluster (one setting for all node groups) or NodeGroup (a change is applied to each autoscaling node group)
	Scope        string                              `json:"scope,omitempty" example:"Cluster"`
	Settings     K8sClusterAutoscalerSettings        `json:"settings"`
	Support      K8sClusterAutoscalerSettingsSupport `json:"support"`
	KeyValueList []KeyValue                          `json:"keyValueList,omitempty"`
}

// SpiderClusterAutoscalerInfo is the CB-Spider response of 'GET|PUT /cluster/{Name}/autoscaler'
type SpiderClusterAutoscalerInfo struct {
	Mechanism string
	Scope     string
	Settings  SpiderClusterAutoscalerSettings
	Support   struct {
		ScaleDownEnabled              string
		ScaleDownUnneededMinutes      string
		ScaleDownUtilizationThreshold string
		ScaleDownDelayAfterAddMinutes string
	}
	KeyValueList []KeyValue
}

// SpiderClusterAutoscalerSettings is the scale-down settings of CB-Spider
type SpiderClusterAutoscalerSettings struct {
	ScaleDownEnabled              *bool    `json:"ScaleDownEnabled,omitempty"`
	ScaleDownUnneededMinutes      *int     `json:"ScaleDownUnneededMinutes,omitempty"`
	ScaleDownUtilizationThreshold *float64 `json:"ScaleDownUtilizationThreshold,omitempty"`
	ScaleDownDelayAfterAddMinutes *int     `json:"ScaleDownDelayAfterAddMinutes,omitempty"`
}

// SpiderClusterAutoscalerSetReq is the CB-Spider request of 'PUT /cluster/{Name}/autoscaler'
type SpiderClusterAutoscalerSetReq struct {
	ConnectionName string
	ReqInfo        SpiderClusterAutoscalerSettings
}
