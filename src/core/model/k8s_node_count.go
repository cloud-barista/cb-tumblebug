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

package model

/*
 * K8s node count recommendation: how many nodes each K8sCluster needs for a workload demand, from what pods can
 * request on one node of its node group and the node price. CB-Tumblebug does not connect to the
 * clusters: the caller gives, per cluster, the node resources as `kubectl describe node` shows them
 * (Allocatable and the Requests of Allocated resources). The spec, price, node groups and autoscaler
 * come from CB-Tumblebug and the CSPs. Nothing is stored; the result is applied with the existing node
 * group autoscaleSize API, and the replicas are divided by the multi-cluster scheduler (e.g., Karmada
 * dynamicWeight).
 */

// RecommendK8sNodeCountReq is the demand to size node groups for
type RecommendK8sNodeCountReq struct {
	// K8sClusterIds are the K8sClusters that may take replicas
	K8sClusterIds []string `json:"k8sClusterIds" validate:"required" example:"k8s-aws,k8s-azure,k8s-gcp"`
	// Replicas is the number of replicas to place over the clusters
	Replicas int `json:"replicas" validate:"required" example:"80"`
	// CpuPerReplica and MemoryPerReplica are the resource requests of one replica (K8s quantities)
	CpuPerReplica    string `json:"cpuPerReplica" validate:"required" example:"250m"`
	MemoryPerReplica string `json:"memoryPerReplica,omitempty" example:"64Mi"`
	// MaxNodesPerCluster caps the nodes the plan gives one cluster (default 5)
	MaxNodesPerCluster int `json:"maxNodesPerCluster,omitempty" example:"3"`
	// ClusterMaxNodes overrides MaxNodesPerCluster for some clusters (K8sClusterId -> max nodes)
	ClusterMaxNodes map[string]int `json:"clusterMaxNodes,omitempty"`
	// MinProviders is the least number of CSPs that must take replicas (default 1)
	MinProviders int `json:"minProviders,omitempty" example:"1"`
	// NodeCapacity gives, for every K8sClusterId, the nodes of the node group to size as `kubectl describe node`
	// shows them. Read them before the workload is deployed and list every node: the smallest Requests is taken as
	// what every node runs (DaemonSet and static pods), the rest as the system pods the cluster runs once (e.g., CoreDNS).
	NodeCapacity map[string][]K8sNodeResources `json:"nodeCapacity" validate:"required"`
}

// K8sResourceQuantities is an amount of CPU and memory in Kubernetes quantities, as kubectl shows them
type K8sResourceQuantities struct {
	Cpu    string `json:"cpu" example:"3920m"`
	Memory string `json:"memory" example:"14837Mi"`
}

// K8sNodeResources is one node as `kubectl describe node` shows it
type K8sNodeResources struct {
	// Allocatable is the "Allocatable" of the node (the spec minus what the CSP reserves for the system)
	Allocatable K8sResourceQuantities `json:"allocatable"`
	// AllocatedRequests is the "Requests" column of "Allocated resources" (what the pods on the node request);
	// a value such as "500m (12%)" is taken as "500m"
	AllocatedRequests K8sResourceQuantities `json:"allocatedRequests"`
}

// K8sNodeCapacity is what pods can request on one node of a node group, from the given node resources
type K8sNodeCapacity struct {
	SpecId      string  `json:"specId" example:"aws+ap-northeast-2+t3a.medium"`
	CspSpecName string  `json:"cspSpecName" example:"t3a.medium"`
	VCPU        int     `json:"vCPU" example:"2"`
	MemoryGiB   float64 `json:"memoryGiB" example:"4"`
	CostPerHour float64 `json:"costPerHour" example:"0.0468"`
	// AllocatableCpu and AllocatableMem are the node allocatable (the spec minus what the CSP reserves for the system)
	AllocatableCpu int `json:"allocatableCpuMilli" example:"1930"`
	AllocatableMem int `json:"allocatableMemoryMiB" example:"3304"`
	// NodeSystemCpu and NodeSystemMem are requested on every node by DaemonSet and static pods (e.g., kube-proxy, CNI):
	// the smallest Requests of the given nodes
	NodeSystemCpu int `json:"nodeSystemCpuMilli" example:"180"`
	NodeSystemMem int `json:"nodeSystemMemoryMiB" example:"104"`
	// PodCpu and PodMem are what other pods can request on one node (allocatable minus node system pods)
	PodCpu int `json:"podCpuMilli" example:"1750"`
	PodMem int `json:"podMemoryMiB" example:"3200"`
	// ClusterSystemCpu and ClusterSystemMem are requested once per cluster by the other system pods (e.g., CoreDNS):
	// the Requests of the given nodes beyond NodeSystemCpu and NodeSystemMem on each
	ClusterSystemCpu int `json:"clusterSystemCpuMilli" example:"320"`
	ClusterSystemMem int `json:"clusterSystemMemoryMiB" example:"604"`
	// CostPerPodCpu is the node price per pod-usable CPU (costPerHour / podCpu cores)
	CostPerPodCpu float64 `json:"costPerPodCpuHour" example:"0.0267"`
	// Source tells where the numbers come from
	Source string `json:"source" example:"nodeCapacity of 2 nodes (node group has 2)"`
}

// RecommendK8sNodeCountCluster is the recommended node count of one K8sCluster
type RecommendK8sNodeCountCluster struct {
	K8sClusterId  string `json:"k8sClusterId" example:"k8s-aws"`
	Provider      string `json:"provider" example:"aws"`
	NodeGroupName string `json:"nodeGroupName" example:"ng1"`
	// Autoscaler is builtin when the CSP scales the node group between min and max by itself, none otherwise
	Autoscaler string `json:"autoscaler" example:"builtin"`
	// AutoscalerSource tells how Autoscaler was found (the CB-Spider autoscaler mechanism and the node group setting)
	AutoscalerSource string          `json:"autoscalerSource,omitempty" example:"mechanism BuiltIn, node group autoscaling on"`
	Node             K8sNodeCapacity `json:"node"`
	CurrentNodes     int             `json:"currentNodes" example:"1"`
	// ReplicasAtCurrentNodes is how many replicas fit on the nodes the cluster has now
	ReplicasAtCurrentNodes int `json:"replicasAtCurrentNodes" example:"7"`
	MaxNodes               int `json:"maxNodes" example:"3"`
	// PodsPerNode replicas fit on one node; BaseNodes is the least node count that runs the cluster system pods
	PodsPerNode int `json:"podsPerNode" example:"7"`
	BaseNodes   int `json:"baseNodes" example:"1"`
	// Replicas is the share of the demand the plan expects this cluster to run, Nodes the nodes for it
	Replicas int `json:"replicas" example:"14"`
	Nodes    int `json:"nodes" example:"2"`
	// ReplicasAtNodes is how many replicas fit on Nodes nodes
	ReplicasAtNodes int     `json:"replicasAtNodes" example:"14"`
	CostPerHour     float64 `json:"costPerHour" example:"0.104"`
	// Recommended node group sizes, for the node group autoscaleSize API
	RecommendedMinNodeSize     int `json:"recommendedMinNodeSize" example:"2"`
	RecommendedDesiredNodeSize int `json:"recommendedDesiredNodeSize" example:"2"`
	RecommendedMaxNodeSize     int `json:"recommendedMaxNodeSize" example:"3"`
	// Reason is set when the cluster is left out of the plan
	Reason string `json:"reason,omitempty"`
}

// RecommendK8sNodeCountResult is the node count recommendation
type RecommendK8sNodeCountResult struct {
	Replicas       int `json:"replicas" example:"80"`
	PlacedReplicas int `json:"placedReplicas" example:"80"`
	// ReplicasAtCurrentNodes is how many replicas fit on the nodes the clusters have now (no change needed when >= replicas)
	ReplicasAtCurrentNodes int  `json:"replicasAtCurrentNodes" example:"60"`
	Feasible               bool `json:"feasible" example:"true"`
	TotalNodes             int  `json:"totalNodes" example:"12"`
	// CostPerHour is the hourly price of all planned nodes; CostPerReplicaHour divides it by the placed replicas
	CostPerHour        float64                        `json:"costPerHour" example:"0.9426"`
	CostPerReplicaHour float64                        `json:"costPerReplicaHour" example:"0.01178"`
	Clusters           []RecommendK8sNodeCountCluster `json:"clusters"`
	Warnings           []string                       `json:"warnings,omitempty"`
}

/*
 * CB-Spider response used by the node count recommendation
 */

// SpiderClusterAutoscalerMechanism is the part of CB-Spider GET /cluster/{Name}/autoscaler the node count recommendation uses
// (Mechanism: BuiltIn, Addon or None)
type SpiderClusterAutoscalerMechanism struct {
	Mechanism string `json:"Mechanism"`
}
