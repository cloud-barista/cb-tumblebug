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

// Package resource is to manage multi-cloud infra resource
package resource

import (
	"errors"
	"fmt"
	"maps"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/common/label"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"sigs.k8s.io/yaml"
)

const (
	kubeconfigAuthModeToken  = "token"
	kubeconfigAuthModeNative = "native"
	kubeconfigAuthModeStatic = "static"

	// kubeconfigConcurrency bounds the CB-Spider calls made at once for one request.
	kubeconfigConcurrency = 8
)

// ErrInvalidK8sMergedKubeconfigReq marks a request the caller has to fix (HTTP 400).
var ErrInvalidK8sMergedKubeconfigReq = errors.New("invalid merged kubeconfig request")

// Lookups replaced by unit tests, which run without kvstore and CB-Spider.
var (
	mergedKubeconfigClusterLoader = getK8sClusterInfo
	mergedKubeconfigClusterLister = listK8sClusterInfo
	mergedKubeconfigLabelFinder   = findK8sClusterInfoByLabel
	mergedKubeconfigRefresher     = GetK8sCluster
	mergedKubeconfigTokenFetcher  = fetchSpiderClusterToken
	mergedKubeconfigNativeFetcher = fetchSpiderClusterKubeconfig
)

// kubeconfigFile is the part of a kubeconfig file this API reads and writes.
type kubeconfigFile struct {
	APIVersion     string             `json:"apiVersion"`
	Kind           string             `json:"kind"`
	Preferences    map[string]any     `json:"preferences"`
	CurrentContext string             `json:"current-context,omitempty"`
	Clusters       []kubeconfigNamed  `json:"clusters"`
	Contexts       []kubeconfigNamedC `json:"contexts"`
	Users          []kubeconfigNamedU `json:"users"`
}

type kubeconfigNamed struct {
	Name    string         `json:"name"`
	Cluster map[string]any `json:"cluster"`
}

type kubeconfigNamedC struct {
	Name    string         `json:"name"`
	Context map[string]any `json:"context"`
}

type kubeconfigNamedU struct {
	Name string         `json:"name"`
	User map[string]any `json:"user"`
}

// kubeconfigTarget is one selected cluster; err is set when it cannot be used.
type kubeconfigTarget struct {
	id   string
	info *model.K8sClusterInfo
	err  error
}

// clusterKubeconfig is the result for one cluster: its entry, and its kubeconfig parts when status is ok.
type clusterKubeconfig struct {
	entry   model.K8sMergedKubeconfigEntry
	cluster map[string]any
	user    map[string]any
}

// GetMergedKubeconfig merges the kubeconfigs of the selected K8sClusters of nsId into one
// kubeconfig, with one context per cluster named {nsId}/{k8sClusterId}.
// Credentials come from CB-Spider, which gets them from the CSP; nothing connects to the clusters.
// A cluster that fails is reported in Clusters and left out of the kubeconfig.
func GetMergedKubeconfig(nsId string, req model.K8sMergedKubeconfigReq) (*model.K8sMergedKubeconfigResponse, error) {
	if err := common.CheckString(nsId); err != nil {
		return nil, fmt.Errorf("%w: nsId: %v", ErrInvalidK8sMergedKubeconfigReq, err)
	}
	authMode := strings.ToLower(strings.TrimSpace(req.AuthMode))
	if authMode == "" {
		authMode = kubeconfigAuthModeToken
	}
	if authMode != kubeconfigAuthModeToken && authMode != kubeconfigAuthModeNative {
		return nil, fmt.Errorf("%w: authMode %q is not supported (use token or native)", ErrInvalidK8sMergedKubeconfigReq, req.AuthMode)
	}

	targets, err := selectKubeconfigTargets(nsId, req)
	if err != nil {
		return nil, err
	}

	results := make([]clusterKubeconfig, len(targets))
	sem := make(chan struct{}, kubeconfigConcurrency)
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = buildClusterKubeconfig(nsId, t, authMode)
		}()
	}
	wg.Wait()

	return mergeClusterKubeconfigs(results)
}

// selectKubeconfigTargets returns the clusters a request names, sorted by ID for a stable output.
// Listed IDs are all returned (failures included) so the caller sees what was left out and why;
// clusters found by label or by listing the namespace are returned only when Active.
func selectKubeconfigTargets(nsId string, req model.K8sMergedKubeconfigReq) ([]kubeconfigTarget, error) {
	var targets []kubeconfigTarget
	seen := map[string]bool{}

	if len(req.K8sClusterIds) > 0 {
		for _, raw := range req.K8sClusterIds {
			id := strings.TrimSpace(raw)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			info, err := mergedKubeconfigClusterLoader(nsId, id)
			switch {
			case err != nil || info == nil:
				targets = append(targets, kubeconfigTarget{id: id, err: fmt.Errorf("K8sCluster(%s) not found in namespace %s", id, nsId)})
			case info.Status != model.K8sClusterActive:
				targets = append(targets, kubeconfigTarget{id: id, info: info, err: fmt.Errorf("K8sCluster(%s) is %s, not Active", id, info.Status)})
			default:
				targets = append(targets, kubeconfigTarget{id: id, info: info})
			}
		}
	} else {
		var list []*model.K8sClusterInfo
		var err error
		if selector := strings.TrimSpace(req.LabelSelector); selector != "" {
			list, err = mergedKubeconfigLabelFinder(nsId, selector)
		} else {
			list, err = mergedKubeconfigClusterLister(nsId)
		}
		if err != nil {
			return nil, err
		}
		for _, info := range list {
			if info == nil || seen[info.Id] || info.Status != model.K8sClusterActive {
				continue
			}
			seen[info.Id] = true
			targets = append(targets, kubeconfigTarget{id: info.Id, info: info})
		}
	}

	sort.Slice(targets, func(i, j int) bool { return targets[i].id < targets[j].id })
	return targets, nil
}

func listK8sClusterInfo(nsId string) ([]*model.K8sClusterInfo, error) {
	ids, err := ListK8sClusterId(nsId)
	if err != nil {
		return nil, err
	}
	list := make([]*model.K8sClusterInfo, 0, len(ids))
	for _, id := range ids {
		if info, err := getK8sClusterInfo(nsId, id); err == nil && info != nil {
			list = append(list, info)
		}
	}
	return list, nil
}

// findK8sClusterInfoByLabel returns the clusters of nsId that match selector.
func findK8sClusterInfoByLabel(nsId, selector string) ([]*model.K8sClusterInfo, error) {
	found, err := label.GetResourcesByLabelSelector(model.StrK8s, fmt.Sprintf("%s=%s,%s", model.LabelNamespace, nsId, selector))
	if err != nil {
		return nil, fmt.Errorf("%w: labelSelector: %v", ErrInvalidK8sMergedKubeconfigReq, err)
	}
	list := make([]*model.K8sClusterInfo, 0, len(found))
	for _, item := range found {
		info, ok := item.(*model.K8sClusterInfo)
		if !ok || info == nil {
			continue
		}
		// The label store is shared by all namespaces: read the cluster back from nsId.
		if stored, err := mergedKubeconfigClusterLoader(nsId, info.Id); err == nil && stored != nil {
			list = append(list, stored)
		}
	}
	return list, nil
}

// buildClusterKubeconfig gets the cluster and user entries of one cluster.
func buildClusterKubeconfig(nsId string, t kubeconfigTarget, authMode string) clusterKubeconfig {
	r := clusterKubeconfig{entry: model.K8sMergedKubeconfigEntry{K8sClusterId: t.id, Status: "failed"}}
	if t.info != nil {
		r.entry.ProviderName = strings.ToLower(t.info.ConnectionConfig.ProviderName)
		r.entry.RegionName = t.info.ConnectionConfig.RegionDetail.RegionName
	}
	if t.err != nil {
		r.entry.Error = t.err.Error()
		return r
	}
	info := t.info

	var raw string
	if authMode == kubeconfigAuthModeNative {
		native, err := mergedKubeconfigNativeFetcher(info.CspResourceName, info.ConnectionName)
		if err != nil {
			r.entry.Error = err.Error()
			return r
		}
		raw = native.Kubeconfig
	} else {
		raw = info.AccessInfo.Kubeconfig
	}

	cluster, user, err := currentClusterAndUser(raw)
	if err != nil && authMode == kubeconfigAuthModeToken {
		// The stored kubeconfig is updated when the cluster is read from CB-Spider. It can be empty
		// or a placeholder (e.g. "Kubeconfig is not ready yet!") from a read made just after creation.
		refreshed, refreshErr := mergedKubeconfigRefresher(nsId, info.Id)
		if refreshErr != nil {
			r.entry.Error = fmt.Sprintf("cannot read the kubeconfig of K8sCluster(%s): %v", info.Id, refreshErr)
			return r
		}
		cluster, user, err = currentClusterAndUser(refreshed.AccessInfo.Kubeconfig)
	}
	if err != nil {
		r.entry.Error = err.Error()
		return r
	}

	_, hasExec := user["exec"]
	switch {
	case !hasExec:
		r.entry.AuthMode = kubeconfigAuthModeStatic
	case authMode == kubeconfigAuthModeNative:
		if execCallsSpider(user) {
			// CB-Spider has no CSP native credentials for some CSPs (e.g. NCP) and returns its own
			// exec plugin, which works only on the CB-Spider host (#2704).
			r.entry.Error = "CB-Spider has no CSP native credentials for this cluster; use authMode token"
			return r
		}
		r.entry.AuthMode = kubeconfigAuthModeNative
	default:
		// The stored exec plugin calls CB-Spider from the CB-Spider host (#2704). Replace it with a
		// bearer token so the kubeconfig works anywhere without CSP CLIs.
		tokenRes, err := mergedKubeconfigTokenFetcher(info.CspResourceName, info.ConnectionName)
		if err != nil {
			r.entry.Error = err.Error()
			return r
		}
		user = map[string]any{"token": tokenRes.ExecCredential.Status.Token}
		r.entry.AuthMode = kubeconfigAuthModeToken
		if exp := tokenRes.ExecCredential.Status.ExpirationTimestamp; exp != nil {
			r.entry.ExpirationTimestamp = *exp
		}
	}

	r.entry.ContextName = nsId + "/" + info.Id
	r.entry.Status = "ok"
	r.cluster = cluster
	r.user = user
	return r
}

// execCallsSpider reports whether a user entry runs CB-Spider's own exec plugin.
func execCallsSpider(user map[string]any) bool {
	exec, ok := user["exec"].(map[string]any)
	if !ok {
		return false
	}
	text := fmt.Sprint(exec["command"], exec["args"])
	return strings.Contains(text, ".spider-credential") || strings.Contains(text, "/spider/cluster/")
}

// currentClusterAndUser returns copies of the cluster and user entries of a kubeconfig's current
// context (or its only context).
func currentClusterAndUser(raw string) (cluster, user map[string]any, err error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil, fmt.Errorf("the cluster has no kubeconfig yet")
	}
	var kc kubeconfigFile
	if err := yaml.Unmarshal([]byte(raw), &kc); err != nil {
		return nil, nil, fmt.Errorf("the cluster kubeconfig is not usable yet (%.40q): %v", raw, err)
	}
	if len(kc.Contexts) == 0 {
		return nil, nil, fmt.Errorf("the cluster kubeconfig has no context")
	}
	ctx := kc.Contexts[0].Context
	for _, c := range kc.Contexts {
		if kc.CurrentContext != "" && c.Name == kc.CurrentContext {
			ctx = c.Context
			break
		}
	}
	clusterName, _ := ctx["cluster"].(string)
	userName, _ := ctx["user"].(string)
	for _, c := range kc.Clusters {
		if c.Name == clusterName {
			cluster = c.Cluster
		}
	}
	for _, u := range kc.Users {
		if u.Name == userName {
			user = u.User
		}
	}
	if cluster == nil || user == nil {
		return nil, nil, fmt.Errorf("the cluster kubeconfig context refers to a missing cluster or user")
	}
	return maps.Clone(cluster), maps.Clone(user), nil
}

// mergeClusterKubeconfigs writes the clusters with status ok into one kubeconfig. Cluster, user and
// context entries all take the context name, so files from other namespaces can be merged too.
func mergeClusterKubeconfigs(results []clusterKubeconfig) (*model.K8sMergedKubeconfigResponse, error) {
	res := &model.K8sMergedKubeconfigResponse{Clusters: make([]model.K8sMergedKubeconfigEntry, 0, len(results))}
	kc := kubeconfigFile{APIVersion: "v1", Kind: "Config", Preferences: map[string]any{}}

	var earliest time.Time
	for _, r := range results {
		res.Clusters = append(res.Clusters, r.entry)
		if r.entry.Status != "ok" {
			res.Failed++
			continue
		}
		res.Succeeded++
		name := r.entry.ContextName
		kc.Clusters = append(kc.Clusters, kubeconfigNamed{Name: name, Cluster: r.cluster})
		kc.Users = append(kc.Users, kubeconfigNamedU{Name: name, User: r.user})
		kc.Contexts = append(kc.Contexts, kubeconfigNamedC{Name: name, Context: map[string]any{"cluster": name, "user": name}})
		if kc.CurrentContext == "" {
			kc.CurrentContext = name
		}
		if t, err := time.Parse(time.RFC3339, r.entry.ExpirationTimestamp); err == nil && (earliest.IsZero() || t.Before(earliest)) {
			earliest = t
			res.EarliestExpirationTimestamp = r.entry.ExpirationTimestamp
		}
	}

	if res.Succeeded > 0 {
		out, err := yaml.Marshal(kc)
		if err != nil {
			return nil, fmt.Errorf("cannot write the merged kubeconfig: %w", err)
		}
		res.Kubeconfig = string(out)
	}
	return res, nil
}
