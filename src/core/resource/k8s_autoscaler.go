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

// Node autoscaler settings of a K8sCluster, through CB-Spider 'GET|PUT /cluster/{Name}/autoscaler'.
// Errors use K8sStorageError (an error with an HTTP status): the CSP or driver not supporting
// a setting → 422, other CB-Spider failures → 502.

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
)

// k8sAutoscalerSpiderAPI is the subset of CB-Spider REST used by the autoscaler APIs.
type k8sAutoscalerSpiderAPI interface {
	GetClusterAutoscaler(cspClusterName, connectionName string) (model.SpiderClusterAutoscalerInfo, error)
	SetClusterAutoscaler(cspClusterName, connectionName string, settings model.SpiderClusterAutoscalerSettings) (model.SpiderClusterAutoscalerInfo, error)
}

// k8sAutoscalerSpider is the CB-Spider client used by the autoscaler APIs (replaced by a fake in tests).
var k8sAutoscalerSpider k8sAutoscalerSpiderAPI = spiderK8sAutoscalerClient{}

type spiderK8sAutoscalerClient struct{}

func (spiderK8sAutoscalerClient) GetClusterAutoscaler(cspClusterName, connectionName string) (model.SpiderClusterAutoscalerInfo, error) {
	u := fmt.Sprintf("%s/cluster/%s/autoscaler?ConnectionName=%s", model.SpiderRestUrl, url.PathEscape(cspClusterName), url.QueryEscape(connectionName))
	var res model.SpiderClusterAutoscalerInfo
	err := spiderCall("GET", u, clientManager.NoBody, false, &res, 2*time.Minute)
	return res, err
}

func (spiderK8sAutoscalerClient) SetClusterAutoscaler(cspClusterName, connectionName string, settings model.SpiderClusterAutoscalerSettings) (model.SpiderClusterAutoscalerInfo, error) {
	u := fmt.Sprintf("%s/cluster/%s/autoscaler", model.SpiderRestUrl, url.PathEscape(cspClusterName))
	body := model.SpiderClusterAutoscalerSetReq{ConnectionName: connectionName, ReqInfo: settings}
	var res model.SpiderClusterAutoscalerInfo
	// AKS applies the profile with a cluster update, which takes minutes.
	err := spiderCall("PUT", u, body, true, &res, 30*time.Minute)
	return res, err
}

func toK8sClusterAutoscalerInfo(k8sClusterId string, s model.SpiderClusterAutoscalerInfo) *model.K8sClusterAutoscalerInfo {
	return &model.K8sClusterAutoscalerInfo{
		K8sClusterId: k8sClusterId,
		Mechanism:    s.Mechanism,
		Scope:        s.Scope,
		Settings: model.K8sClusterAutoscalerSettings{
			ScaleDownEnabled:              s.Settings.ScaleDownEnabled,
			ScaleDownUnneededMinutes:      s.Settings.ScaleDownUnneededMinutes,
			ScaleDownUtilizationThreshold: s.Settings.ScaleDownUtilizationThreshold,
			ScaleDownDelayAfterAddMinutes: s.Settings.ScaleDownDelayAfterAddMinutes,
		},
		Support: model.K8sClusterAutoscalerSettingsSupport{
			ScaleDownEnabled:              s.Support.ScaleDownEnabled,
			ScaleDownUnneededMinutes:      s.Support.ScaleDownUnneededMinutes,
			ScaleDownUtilizationThreshold: s.Support.ScaleDownUtilizationThreshold,
			ScaleDownDelayAfterAddMinutes: s.Support.ScaleDownDelayAfterAddMinutes,
		},
		KeyValueList: s.KeyValueList,
	}
}

// GetK8sClusterAutoscaler returns the node autoscaler of a K8sCluster and its scale-down settings.
func GetK8sClusterAutoscaler(nsId, k8sClusterId string) (*model.K8sClusterAutoscalerInfo, error) {
	info, err := loadK8sClusterForStorage(nsId, k8sClusterId)
	if err != nil {
		return nil, err
	}
	if err := requireK8sClusterAtSpider(info); err != nil {
		return nil, err
	}
	res, err := k8sAutoscalerSpider.GetClusterAutoscaler(info.CspResourceName, info.ConnectionName)
	if err != nil {
		return nil, spiderK8sStorageError(err, "failed to get the autoscaler of K8sCluster(%s) from CB-Spider", k8sClusterId)
	}
	return toK8sClusterAutoscalerInfo(k8sClusterId, res), nil
}

// ValidateK8sClusterAutoscalerSettings checks the ranges every CSP accepts and that something is requested.
func ValidateK8sClusterAutoscalerSettings(s *model.K8sClusterAutoscalerSettings) error {
	if s == nil || (s.ScaleDownEnabled == nil && s.ScaleDownUnneededMinutes == nil && s.ScaleDownUtilizationThreshold == nil && s.ScaleDownDelayAfterAddMinutes == nil) {
		return newK8sStorageError(http.StatusBadRequest, "no autoscaler setting is given")
	}
	if v := s.ScaleDownUnneededMinutes; v != nil && (*v < 1 || *v > 1440) {
		return newK8sStorageError(http.StatusBadRequest, "scaleDownUnneededMinutes(%d) must be between 1 and 1440", *v)
	}
	if v := s.ScaleDownDelayAfterAddMinutes; v != nil && (*v < 1 || *v > 1440) {
		return newK8sStorageError(http.StatusBadRequest, "scaleDownDelayAfterAddMinutes(%d) must be between 1 and 1440", *v)
	}
	if v := s.ScaleDownUtilizationThreshold; v != nil && (*v <= 0 || *v > 1) {
		return newK8sStorageError(http.StatusBadRequest, "scaleDownUtilizationThreshold(%g) must be greater than 0 and at most 1", *v)
	}
	return nil
}

// SetK8sClusterAutoscaler changes the given scale-down settings of a K8sCluster and leaves the others.
// A setting the CSP cannot write is rejected (422) before anything is changed.
func SetK8sClusterAutoscaler(nsId, k8sClusterId string, req *model.K8sClusterAutoscalerSettings) (*model.K8sClusterAutoscalerInfo, error) {
	if err := ValidateK8sClusterAutoscalerSettings(req); err != nil {
		return nil, err
	}
	info, err := loadK8sClusterForStorage(nsId, k8sClusterId)
	if err != nil {
		return nil, err
	}
	if err := requireK8sClusterAtSpider(info); err != nil {
		return nil, err
	}
	if info.Status != model.K8sClusterActive {
		return nil, newK8sStorageError(http.StatusConflict, "K8sCluster(%s) must be Active to change its autoscaler (status: %s)", k8sClusterId, info.Status)
	}
	res, err := k8sAutoscalerSpider.SetClusterAutoscaler(info.CspResourceName, info.ConnectionName, model.SpiderClusterAutoscalerSettings{
		ScaleDownEnabled:              req.ScaleDownEnabled,
		ScaleDownUnneededMinutes:      req.ScaleDownUnneededMinutes,
		ScaleDownUtilizationThreshold: req.ScaleDownUtilizationThreshold,
		ScaleDownDelayAfterAddMinutes: req.ScaleDownDelayAfterAddMinutes,
	})
	if err != nil {
		return nil, spiderK8sStorageError(err, "failed to set the autoscaler of K8sCluster(%s) through CB-Spider", k8sClusterId)
	}
	return toK8sClusterAutoscalerInfo(k8sClusterId, res), nil
}
