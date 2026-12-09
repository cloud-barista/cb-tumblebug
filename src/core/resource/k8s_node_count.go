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

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
)

/*
 * K8s node count recommendation.
 *
 * The nominal vCPU and memory of a spec are not what pods get. Every CSP reserves part of each node for
 * the system (kube-reserved, system-reserved, eviction threshold), every node runs DaemonSet and static
 * pods, and each cluster runs other system pods (e.g., CoreDNS). These differ by CSP, spec, Kubernetes
 * version, add-ons and user settings, and live inside the cluster. CB-Tumblebug does not connect to the
 * clusters, so the caller gives them (nodeCapacity: what `kubectl describe node` shows); CB-Tumblebug adds
 * what comes from the CSPs (spec, price, node groups, autoscaler) and compares the clusters.
 *
 * The plan answers one question: how many nodes each cluster needs so that the demand fits, at the
 * least node cost. It does not divide replicas among clusters at run time (a multi-cluster scheduler
 * such as Karmada does that from the nodes that exist) and stores nothing.
 */

const (
	k8sAutoscalerBuiltin         = "builtin"
	k8sAutoscalerNone            = "none"
	k8sNodeCountDefaultMaxNodes  = 5
	k8sNodeCountMaxClusters      = 50
	k8sNodeCountMaxReplicas      = 10000
	k8sNodeCountMaxNodesPerGroup = 1000
	k8sNodeCountParallel         = 10
)

// Package variables so tests can replace the lookups.
var (
	k8sNodeCountGetCluster    = GetK8sCluster
	k8sNodeCountGetSpec       = func(specId string) (model.SpecInfo, error) { return GetSpec(model.SystemCommonNs, specId) }
	k8sNodeCountGetAutoscaler = spiderGetClusterAutoscalerMechanism
)

func spiderGetClusterAutoscalerMechanism(cspClusterName, connectionName string) (model.SpiderClusterAutoscalerMechanism, error) {
	u := fmt.Sprintf("%s/cluster/%s/autoscaler?ConnectionName=%s", model.SpiderRestUrl, url.PathEscape(cspClusterName), url.QueryEscape(connectionName))
	var res model.SpiderClusterAutoscalerMechanism
	err := spiderCall("GET", u, clientManager.NoBody, false, &res, 2*time.Minute)
	return res, err
}

// K8sNodeCountError is an error with the HTTP status the REST layer should return.
type K8sNodeCountError struct {
	StatusCode int
	Err        error
}

func (e *K8sNodeCountError) Error() string { return e.Err.Error() }
func (e *K8sNodeCountError) Unwrap() error { return e.Err }

func newK8sNodeCountError(code int, format string, args ...any) error {
	return &K8sNodeCountError{StatusCode: code, Err: fmt.Errorf(format, args...)}
}

// K8sNodeCountErrorCode returns the HTTP status of a node count recommendation error (500 when unknown).
func K8sNodeCountErrorCode(err error) int {
	var se *K8sNodeCountError
	if errors.As(err, &se) {
		return se.StatusCode
	}
	return http.StatusInternalServerError
}

/*
 * Node capacity given by the caller
 */

// k8sNodeCapacityOf turns the given nodes of a node group into the node capacity of the plan: the smallest
// allocatable, the smallest requests as what every node runs, and the requests beyond that as the system pods
// the cluster runs once. It returns an error for a quantity that is not valid.
func k8sNodeCapacityOf(spec model.SpecInfo, specId string, nodes []model.K8sNodeResources, groupNodes int) (model.K8sNodeCapacity, error) {
	nc := model.K8sNodeCapacity{SpecId: specId, CspSpecName: spec.CspSpecName, VCPU: int(spec.VCPU), MemoryGiB: float64(spec.MemoryGiB), CostPerHour: float64(spec.CostPerHour)}
	if len(nodes) == 0 {
		return nc, fmt.Errorf("no node given")
	}
	var sumCpu, sumMem int
	for i, n := range nodes {
		ac, err := parseNodeCpuMilli(n.Allocatable.Cpu, false)
		if err != nil {
			return nc, fmt.Errorf("node %d allocatable.cpu: %v", i, err)
		}
		am, err := parseNodeMemoryMiB(n.Allocatable.Memory, false)
		if err != nil {
			return nc, fmt.Errorf("node %d allocatable.memory: %v", i, err)
		}
		rc, err := parseNodeCpuMilli(n.AllocatedRequests.Cpu, true)
		if err != nil {
			return nc, fmt.Errorf("node %d allocatedRequests.cpu: %v", i, err)
		}
		rm, err := parseNodeMemoryMiB(n.AllocatedRequests.Memory, true)
		if err != nil {
			return nc, fmt.Errorf("node %d allocatedRequests.memory: %v", i, err)
		}
		if i == 0 || ac < nc.AllocatableCpu {
			nc.AllocatableCpu = ac
		}
		if i == 0 || am < nc.AllocatableMem {
			nc.AllocatableMem = am
		}
		if i == 0 || rc < nc.NodeSystemCpu {
			nc.NodeSystemCpu = rc
		}
		if i == 0 || rm < nc.NodeSystemMem {
			nc.NodeSystemMem = rm
		}
		sumCpu += rc
		sumMem += rm
	}
	nc.PodCpu = max(nc.AllocatableCpu-nc.NodeSystemCpu, 0)
	nc.PodMem = max(nc.AllocatableMem-nc.NodeSystemMem, 0)
	nc.ClusterSystemCpu = max(sumCpu-len(nodes)*nc.NodeSystemCpu, 0)
	nc.ClusterSystemMem = max(sumMem-len(nodes)*nc.NodeSystemMem, 0)
	if nc.PodCpu > 0 && nc.CostPerHour > 0 {
		nc.CostPerPodCpu = nc.CostPerHour / (float64(nc.PodCpu) / 1000)
	}
	nc.Source = fmt.Sprintf("nodeCapacity of %d nodes (node group has %d)", len(nodes), groupNodes)
	return nc, nil
}

// k8sAutoscalerOf tells whether the CSP scales the node group between min and max by itself: the CSP
// runs a node autoscaler (CB-Spider mechanism BuiltIn or Addon) and autoscaling is on for the node group.
// When the mechanism cannot be read, the node group is treated as having none (held at the planned size).
func k8sAutoscalerOf(c *model.K8sClusterInfo, ng *model.K8sNodeGroupInfo) (string, string) {
	m, err := k8sNodeCountGetAutoscaler(c.CspResourceName, c.ConnectionName)
	if err != nil {
		return k8sAutoscalerNone, fmt.Sprintf("autoscaler not readable (%v); held at the planned size", err)
	}
	onOff := "off"
	if ng.OnAutoScaling {
		onOff = "on"
	}
	src := fmt.Sprintf("mechanism %s, node group autoscaling %s", m.Mechanism, onOff)
	if (m.Mechanism == "BuiltIn" || m.Mechanism == "Addon") && ng.OnAutoScaling {
		return k8sAutoscalerBuiltin, src
	}
	return k8sAutoscalerNone, src
}

// resolveK8sNodeSpec finds the spec of a node group: its SpecId is a CB-Tumblebug spec ID, or the CSP spec name.
func resolveK8sNodeSpec(c *model.K8sClusterInfo, ng *model.K8sNodeGroupInfo) (model.SpecInfo, string, error) {
	tries := []string{ng.SpecId}
	if !strings.Contains(ng.SpecId, "+") {
		provider := strings.ToLower(c.ConnectionConfig.ProviderName)
		region := c.ConnectionConfig.RegionDetail.RegionName
		tries = append(tries, provider+"+"+region+"+"+ng.SpecId)
	}
	var lastErr error
	for _, id := range tries {
		if id == "" {
			continue
		}
		spec, err := k8sNodeCountGetSpec(id)
		if err == nil {
			return spec, id, nil
		}
		lastErr = err
	}
	return model.SpecInfo{}, ng.SpecId, fmt.Errorf("spec %s not found: %v", ng.SpecId, lastErr)
}

// k8sNodeCountNodeGroup picks the node group the plan sizes: the one with the most nodes.
func k8sNodeCountNodeGroup(c *model.K8sClusterInfo) *model.K8sNodeGroupInfo {
	var best *model.K8sNodeGroupInfo
	bestNodes := -1
	for i := range c.K8sNodeGroupList {
		ng := &c.K8sNodeGroupList[i]
		n := len(ng.K8sNodes)
		if n == 0 && ng.Status == model.K8sNodeGroupActive {
			n = ng.DesiredNodeSize
		}
		if n > bestNodes {
			best, bestNodes = ng, n
		}
	}
	return best
}

// k8sGroupNodes is the node count of a node group: its nodes, or its desired size when the nodes are not listed.
func k8sGroupNodes(ng *model.K8sNodeGroupInfo) int {
	if n := len(ng.K8sNodes); n > 0 {
		return n
	}
	return ng.DesiredNodeSize
}

// k8sNodeCountCluster reads one K8sCluster and combines its node group with the given node resources. Reason is set
// when it cannot be sized.
func k8sNodeCountCluster(nsId, k8sClusterId string, nodes []model.K8sNodeResources) model.RecommendK8sNodeCountCluster {
	out := model.RecommendK8sNodeCountCluster{K8sClusterId: k8sClusterId}
	c, err := k8sNodeCountGetCluster(nsId, k8sClusterId)
	if err != nil || c == nil {
		out.Reason = fmt.Sprintf("K8sCluster not available: %v", err)
		return out
	}
	if c.Status != model.K8sClusterActive {
		out.Reason = fmt.Sprintf("K8sCluster is %s, not %s", c.Status, model.K8sClusterActive)
		return out
	}
	out.Provider = strings.ToLower(c.ConnectionConfig.ProviderName)
	ng := k8sNodeCountNodeGroup(c)
	if ng == nil {
		out.Reason = "no node group"
		return out
	}
	out.NodeGroupName = ng.Name
	spec, specId, err := resolveK8sNodeSpec(c, ng)
	if err != nil {
		out.Reason = err.Error()
		return out
	}
	if spec.CostPerHour <= 0 {
		out.Reason = fmt.Sprintf("no price for spec %s", specId)
		return out
	}
	out.CurrentNodes = k8sGroupNodes(ng)
	if out.Node, err = k8sNodeCapacityOf(spec, specId, nodes, out.CurrentNodes); err != nil {
		out.Reason = fmt.Sprintf("nodeCapacity: %v", err)
		return out
	}
	out.Autoscaler, out.AutoscalerSource = k8sAutoscalerOf(c, ng)
	return out
}

/*
 * Planner (pure functions)
 */

// sizingMember is a cluster as the planner sees it.
type sizingMember struct {
	id, provider string
	// cpu and mem are the requests of one replica; podCpu and podMem what pods can request on one node;
	// sysCpu and sysMem the requests of the cluster system Deployments, which run on some node of the cluster
	cpu, mem, podCpu, podMem, sysCpu, sysMem int
	// podsPerNode replicas fit on one node; baseNodes is the least node count that runs the system pods
	podsPerNode, baseNodes int
	nodeCost               float64
	maxNodes               int
}

// capacity is how many replicas fit on nodes nodes: per node at most podsPerNode, minus the cluster system pods
// and the pieces they leave on the nodes they run on.
func (m sizingMember) capacity(nodes int) int {
	if nodes <= 0 || m.cpu <= 0 {
		return 0
	}
	n := min(nodes*m.podsPerNode, sizingFit(nodes, m.podCpu, m.sysCpu, m.cpu))
	if m.mem > 0 {
		n = min(n, sizingFit(nodes, m.podMem, m.sysMem, m.mem))
	}
	return n
}

// sizingFit counts the replicas of size req that fit on nodes nodes of pod units each, when the cluster system
// pods (sys units) run on some of them. The scheduler spreads the system pods (e.g., two CoreDNS replicas on
// two nodes), so they are counted on one node more than they need; each of those nodes may keep a piece smaller
// than one replica (12/06 measurement: AKS 11 and GKE 1 replicas where the pooled count gave 12 and 2).
func sizingFit(nodes, pod, sys, req int) int {
	if pod <= 0 {
		return 0
	}
	perNode := pod / req
	if sys <= 0 {
		return nodes * perNode
	}
	h := min(nodes, (sys+pod-1)/pod+1)
	return (nodes-h)*perNode + max(0, (h*pod-sys)/req-(h-1))
}

func (m sizingMember) maxReplicas() int { return m.capacity(m.maxNodes) }

// nodesFor returns the nodes r replicas need (at least baseNodes).
func (m sizingMember) nodesFor(r int) int {
	for n := m.baseNodes; n <= k8sNodeCountMaxNodesPerGroup; n++ {
		if m.capacity(n) >= r {
			return n
		}
	}
	return math.MaxInt32
}

// unitCost is the price per replica on a fully used additional node.
func (m sizingMember) unitCost() float64 {
	if m.podsPerNode <= 0 {
		return math.Inf(1)
	}
	return m.nodeCost / float64(m.podsPerNode)
}

func newSizingMember(c model.RecommendK8sNodeCountCluster, cpu, mem, maxNodes int) sizingMember {
	m := sizingMember{
		id: c.K8sClusterId, provider: c.Provider, nodeCost: c.Node.CostPerHour, maxNodes: maxNodes,
		cpu: cpu, mem: mem, podCpu: c.Node.PodCpu, podMem: c.Node.PodMem, sysCpu: c.Node.ClusterSystemCpu, sysMem: c.Node.ClusterSystemMem,
	}
	if cpu > 0 && m.podCpu > 0 {
		m.podsPerNode = m.podCpu / cpu
		if mem > 0 {
			m.podsPerNode = min(m.podsPerNode, max(0, m.podMem)/mem)
		}
	}
	m.baseNodes = 1
	for m.baseNodes < 10 && (m.baseNodes*m.podCpu < m.sysCpu || m.baseNodes*m.podMem < m.sysMem) {
		m.baseNodes++
	}
	return m
}

// sizingCost is the hourly price of the nodes a split needs, and the replicas it cannot place.
func sizingCost(members []sizingMember, r map[string]int) (float64, int) {
	total, unplaced := 0.0, 0
	for _, m := range members {
		n := r[m.id]
		if n > m.maxReplicas() {
			unplaced += n - m.maxReplicas()
			n = m.maxReplicas()
		}
		total += float64(m.nodesFor(n)) * m.nodeCost
	}
	return total, unplaced
}

func sizingProviders(members []sizingMember, r map[string]int) int {
	p := map[string]bool{}
	for _, m := range members {
		if r[m.id] > 0 {
			p[m.provider] = true
		}
	}
	return len(p)
}

// planNodeSizing splits replicas over the members for the least node cost. Every member keeps at
// least its base nodes (the cluster exists), so free room on those nodes is used first.
func planNodeSizing(members []sizingMember, replicas, minProviders int) (map[string]int, []string) {
	var warnings []string
	r := map[string]int{}
	left := replicas

	// Seed one replica on the cheapest member of each of the cheapest minProviders CSPs.
	best := map[string]sizingMember{}
	for _, m := range members {
		if m.maxReplicas() == 0 {
			continue
		}
		if b, ok := best[m.provider]; !ok || m.unitCost() < b.unitCost() || (m.unitCost() == b.unitCost() && m.id < b.id) {
			best[m.provider] = m
		}
	}
	var seeds []sizingMember
	for _, m := range best {
		seeds = append(seeds, m)
	}
	sort.Slice(seeds, func(i, j int) bool {
		if seeds[i].unitCost() != seeds[j].unitCost() {
			return seeds[i].unitCost() < seeds[j].unitCost()
		}
		return seeds[i].id < seeds[j].id
	})
	if len(seeds) < minProviders {
		warnings = append(warnings, fmt.Sprintf("only %d CSPs can take replicas; minProviders is %d", len(seeds), minProviders))
	}
	for i := 0; i < len(seeds) && i < minProviders && left > 0; i++ {
		r[seeds[i].id]++
		left--
	}

	// Greedy: a free slot on a node that runs anyway costs nothing; a new node costs its price per replica it will hold.
	for left > 0 {
		var pick *sizingMember
		pickScore := math.Inf(1)
		for i := range members {
			m := &members[i]
			if r[m.id] >= m.maxReplicas() {
				continue
			}
			score := 0.0
			if r[m.id] >= m.capacity(m.nodesFor(r[m.id])) {
				score = m.nodeCost / float64(max(1, min(m.podsPerNode, left)))
			}
			if pick == nil || score < pickScore ||
				(score == pickScore && (m.unitCost() < pick.unitCost() || (m.unitCost() == pick.unitCost() && m.id < pick.id))) {
				pick, pickScore = m, score
			}
		}
		if pick == nil {
			warnings = append(warnings, fmt.Sprintf("%d replicas do not fit within the max nodes of the clusters; raise maxNodesPerCluster or add clusters", left))
			break
		}
		r[pick.id]++
		left--
	}

	improveNodeSizing(members, r, replicas, min(minProviders, len(seeds)))
	return r, warnings
}

// improveNodeSizing moves blocks of replicas between members while that lowers the hourly cost,
// places no fewer replicas and keeps minProviders CSPs. Blocks, not single replicas: moving one
// replica often changes no node count, so single moves stop at a plateau.
func improveNodeSizing(members []sizingMember, r map[string]int, replicas, minProviders int) {
	curCost, curUnplaced := sizingCost(members, r)
	for iter := 0; iter < replicas*len(members); iter++ {
		bestCost, bestFrom, bestTo, bestK := curCost-1e-9, "", "", 0
		for _, from := range members {
			for _, to := range members {
				if to.id == from.id {
					continue
				}
				for k := 1; k <= r[from.id] && r[to.id]+k <= to.maxReplicas(); k++ {
					r[from.id] -= k
					r[to.id] += k
					if sizingProviders(members, r) >= minProviders {
						if c, u := sizingCost(members, r); u <= curUnplaced && c < bestCost {
							bestCost, bestFrom, bestTo, bestK = c, from.id, to.id, k
						}
					}
					r[from.id] += k
					r[to.id] -= k
				}
			}
		}
		if bestFrom == "" {
			return
		}
		r[bestFrom] -= bestK
		r[bestTo] += bestK
		curCost, curUnplaced = sizingCost(members, r)
	}
}

// buildK8sNodeCount computes the plan for clusters of known capacity.
func buildK8sNodeCount(clusters []model.RecommendK8sNodeCountCluster, req model.RecommendK8sNodeCountReq) (*model.RecommendK8sNodeCountResult, error) {
	cpu, err := parseK8sCpuMilli(req.CpuPerReplica)
	if err != nil {
		return nil, newK8sNodeCountError(http.StatusBadRequest, "cpuPerReplica: %v", err)
	}
	mem, err := parseK8sMemoryMiB(req.MemoryPerReplica)
	if err != nil {
		return nil, newK8sNodeCountError(http.StatusBadRequest, "memoryPerReplica: %v", err)
	}
	res := &model.RecommendK8sNodeCountResult{Replicas: req.Replicas, Clusters: []model.RecommendK8sNodeCountCluster{}}

	var members []sizingMember
	idx := map[string]int{}
	for _, c := range clusters {
		if c.Reason != "" {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s left out: %s", c.K8sClusterId, c.Reason))
			res.Clusters = append(res.Clusters, c)
			continue
		}
		maxNodes := req.MaxNodesPerCluster
		if v, ok := req.ClusterMaxNodes[c.K8sClusterId]; ok && v > 0 {
			maxNodes = v
		}
		m := newSizingMember(c, cpu, mem, maxNodes)
		if c.Node.ClusterSystemCpu == 0 && c.Node.ClusterSystemMem == 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: the given nodes do not tell the system pods that run once per cluster (e.g., CoreDNS) from those on every node (e.g., one node given), so all of them are counted on every node and the plan may ask for more nodes than needed", c.K8sClusterId))
		}
		if m.podsPerNode == 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: a replica (%dm CPU, %dMi) does not fit on a %s node (%dm, %dMi for pods)", c.K8sClusterId, cpu, mem, c.Node.CspSpecName, c.Node.PodCpu, c.Node.PodMem))
		}
		idx[c.K8sClusterId] = len(res.Clusters)
		res.Clusters = append(res.Clusters, c)
		members = append(members, m)
	}
	if len(members) == 0 {
		return nil, newK8sNodeCountError(http.StatusUnprocessableEntity, "no K8sCluster can be sized: %s", strings.Join(res.Warnings, "; "))
	}

	split, warns := planNodeSizing(members, req.Replicas, req.MinProviders)
	res.Warnings = append(res.Warnings, warns...)

	for _, m := range members {
		c := &res.Clusters[idx[m.id]]
		r := min(split[m.id], m.maxReplicas())
		c.MaxNodes, c.PodsPerNode, c.BaseNodes = m.maxNodes, m.podsPerNode, m.baseNodes
		c.Replicas, c.Nodes = r, m.nodesFor(r)
		c.ReplicasAtNodes = m.capacity(c.Nodes)
		c.ReplicasAtCurrentNodes = m.capacity(c.CurrentNodes)
		res.ReplicasAtCurrentNodes += c.ReplicasAtCurrentNodes
		c.CostPerHour = math.Round(float64(c.Nodes)*m.nodeCost*1e4) / 1e4
		// With a CSP autoscaler the planned nodes become the floor and the autoscaler may grow to maxNodes;
		// without one the node group is held at the planned size.
		c.RecommendedMinNodeSize, c.RecommendedDesiredNodeSize, c.RecommendedMaxNodeSize = c.Nodes, c.Nodes, c.Nodes
		if c.Autoscaler == k8sAutoscalerBuiltin {
			c.RecommendedMaxNodeSize = max(c.Nodes, m.maxNodes)
		}
		res.PlacedReplicas += r
		res.TotalNodes += c.Nodes
		res.CostPerHour += float64(c.Nodes) * m.nodeCost
	}
	providers := sizingProviders(members, split)
	res.CostPerHour = math.Round(res.CostPerHour*1e4) / 1e4
	if res.PlacedReplicas > 0 {
		res.CostPerReplicaHour = math.Round(res.CostPerHour/float64(res.PlacedReplicas)*1e5) / 1e5
	}
	res.Feasible = res.PlacedReplicas == req.Replicas && providers >= req.MinProviders
	if providers < req.MinProviders {
		res.Warnings = append(res.Warnings, fmt.Sprintf("replicas span %d CSPs; minProviders is %d", providers, req.MinProviders))
	}
	return res, nil
}

func normalizeK8sNodeCountReq(req *model.RecommendK8sNodeCountReq) error {
	if len(req.K8sClusterIds) == 0 {
		return newK8sNodeCountError(http.StatusBadRequest, "k8sClusterIds is required")
	}
	if len(req.K8sClusterIds) > k8sNodeCountMaxClusters {
		return newK8sNodeCountError(http.StatusBadRequest, "at most %d k8sClusterIds", k8sNodeCountMaxClusters)
	}
	seen := map[string]bool{}
	for _, id := range req.K8sClusterIds {
		if err := common.CheckString(id); err != nil {
			return newK8sNodeCountError(http.StatusBadRequest, "k8sClusterIds: %q: %v", id, err)
		}
		if seen[id] {
			return newK8sNodeCountError(http.StatusBadRequest, "k8sClusterIds: %q is listed twice", id)
		}
		seen[id] = true
	}
	if req.Replicas <= 0 || req.Replicas > k8sNodeCountMaxReplicas {
		return newK8sNodeCountError(http.StatusBadRequest, "replicas must be 1 to %d", k8sNodeCountMaxReplicas)
	}
	if strings.TrimSpace(req.CpuPerReplica) == "" {
		return newK8sNodeCountError(http.StatusBadRequest, "cpuPerReplica is required")
	}
	if req.MaxNodesPerCluster < 0 || req.MaxNodesPerCluster > k8sNodeCountMaxNodesPerGroup {
		return newK8sNodeCountError(http.StatusBadRequest, "maxNodesPerCluster must be 0 (default %d) to %d", k8sNodeCountDefaultMaxNodes, k8sNodeCountMaxNodesPerGroup)
	}
	if req.MaxNodesPerCluster == 0 {
		req.MaxNodesPerCluster = k8sNodeCountDefaultMaxNodes
	}
	for id, v := range req.ClusterMaxNodes {
		if !seen[id] {
			return newK8sNodeCountError(http.StatusBadRequest, "clusterMaxNodes: %q is not in k8sClusterIds", id)
		}
		if v <= 0 || v > k8sNodeCountMaxNodesPerGroup {
			return newK8sNodeCountError(http.StatusBadRequest, "clusterMaxNodes[%s] must be 1 to %d", id, k8sNodeCountMaxNodesPerGroup)
		}
	}
	if req.MinProviders < 0 {
		return newK8sNodeCountError(http.StatusBadRequest, "minProviders must be 0 (default 1) or more")
	}
	for id := range req.NodeCapacity {
		if !seen[id] {
			return newK8sNodeCountError(http.StatusBadRequest, "nodeCapacity: %q is not in k8sClusterIds", id)
		}
	}
	for _, id := range req.K8sClusterIds {
		nodes := req.NodeCapacity[id]
		if len(nodes) == 0 {
			return newK8sNodeCountError(http.StatusBadRequest, "nodeCapacity[%s] is required: the nodes of the cluster as `kubectl describe node` shows them", id)
		}
		if len(nodes) > k8sNodeCountMaxNodesPerGroup {
			return newK8sNodeCountError(http.StatusBadRequest, "nodeCapacity[%s]: at most %d nodes", id, k8sNodeCountMaxNodesPerGroup)
		}
		if _, err := k8sNodeCapacityOf(model.SpecInfo{}, "", nodes, 0); err != nil {
			return newK8sNodeCountError(http.StatusBadRequest, "nodeCapacity[%s]: %v", id, err)
		}
	}
	if req.MinProviders == 0 {
		req.MinProviders = 1
	}
	return nil
}

// RecommendK8sNodeCount returns how many nodes each K8sCluster needs for the demand. It reads the
// clusters, specs and autoscalers and stores nothing; the node resources come with the request.
func RecommendK8sNodeCount(nsId string, req *model.RecommendK8sNodeCountReq) (*model.RecommendK8sNodeCountResult, error) {
	if err := common.CheckString(nsId); err != nil {
		return nil, newK8sNodeCountError(http.StatusBadRequest, "invalid nsId: %v", err)
	}
	if req == nil {
		return nil, newK8sNodeCountError(http.StatusBadRequest, "request body is required")
	}
	if err := normalizeK8sNodeCountReq(req); err != nil {
		return nil, err
	}
	// Each cluster reads its autoscaler through CB-Spider; read them in parallel.
	clusters := make([]model.RecommendK8sNodeCountCluster, len(req.K8sClusterIds))
	var wg sync.WaitGroup
	sem := make(chan struct{}, k8sNodeCountParallel)
	for i, id := range req.K8sClusterIds {
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			clusters[i] = k8sNodeCountCluster(nsId, id, req.NodeCapacity[id])
		}(i, id)
	}
	wg.Wait()
	return buildK8sNodeCount(clusters, *req)
}

/*
 * Kubernetes quantities (CPU in millicores, memory in MiB)
 */

func parseK8sCpuMilli(q string) (int, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return 0, fmt.Errorf("empty CPU quantity")
	}
	num, mult := q, 1000.0
	if strings.HasSuffix(q, "m") {
		num, mult = strings.TrimSuffix(q, "m"), 1
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || v <= 0 || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("invalid CPU quantity %q", q)
	}
	return int(math.Ceil(v * mult)), nil
}

// nodeQuantity takes the quantity of a `kubectl describe node` value such as "500m (12%)".
func nodeQuantity(q string) string {
	if f := strings.Fields(q); len(f) > 0 {
		return f[0]
	}
	return ""
}

// parseNodeCpuMilli parses a node CPU quantity in millicores; zero is allowed for requests.
func parseNodeCpuMilli(q string, isRequest bool) (int, error) {
	q = nodeQuantity(q)
	if isRequest && (q == "0" || q == "0m") {
		return 0, nil
	}
	return parseK8sCpuMilli(q)
}

// parseNodeMemoryMiB parses a node memory quantity in MiB: allocatable rounded down, requests rounded up;
// zero is allowed for requests.
func parseNodeMemoryMiB(q string, isRequest bool) (int, error) {
	q = nodeQuantity(q)
	b, ok := k8sMemoryBytes(q)
	if !ok || (b == 0 && !isRequest) {
		return 0, fmt.Errorf("invalid memory quantity %q", q)
	}
	if isRequest {
		return int(math.Ceil(b / (1 << 20))), nil
	}
	return int(b / (1 << 20)), nil
}

func parseK8sMemoryMiB(q string) (int, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return 0, nil
	}
	b, ok := k8sMemoryBytes(q)
	if !ok || b <= 0 {
		return 0, fmt.Errorf("invalid memory quantity %q", q)
	}
	return int(math.Ceil(b / (1 << 20))), nil
}

// k8sMemoryBytes parses a memory quantity (e.g., 64Mi, 15192060Ki, 128M, 1073741824) into bytes.
func k8sMemoryBytes(q string) (float64, bool) {
	q = strings.TrimSpace(q)
	if q == "" {
		return 0, false
	}
	units := []struct {
		suffix string
		bytes  float64
	}{
		{"Ki", 1 << 10}, {"Mi", 1 << 20}, {"Gi", 1 << 30}, {"Ti", 1 << 40},
		{"k", 1e3}, {"M", 1e6}, {"G", 1e9}, {"T", 1e12},
	}
	mult, num := 1.0, q
	for _, u := range units {
		if strings.HasSuffix(q, u.suffix) {
			mult, num = u.bytes, strings.TrimSuffix(q, u.suffix)
			break
		}
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || v < 0 || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, false
	}
	return v * mult, true
}
