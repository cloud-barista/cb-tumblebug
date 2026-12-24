/*
Copyright 2023 The Cloud-Barista Authors.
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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/common/label"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/core/model/csp"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
	validator "github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

// K8sClusterReqStructLevelValidation is a function to validate 'model.K8sClusterReq' object.
func K8sClusterReqStructLevelValidation(sl validator.StructLevel) {

	u := sl.Current().Interface().(model.K8sClusterReq)

	err := common.CheckString(u.Name)
	if err != nil {
		// ReportError(field interface{}, fieldName, structFieldName, tag, param string)
		sl.ReportError(u.Name, "name", "Name", err.Error(), "")
	}
}

var holdingK8sClusterMap sync.Map

// HandleK8sClusterAction is func to handle actions to K8sCluster
func HandleK8sClusterAction(nsId string, k8sClusterId string, action string) (string, error) {
	action = common.ToLower(action)

	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return "", err
	}

	err = common.CheckString(k8sClusterId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return "", err
	}

	check, _ := CheckK8sCluster(nsId, k8sClusterId)

	if !check {
		err := fmt.Errorf("The K8sCluster %s does not exist.", k8sClusterId)
		return err.Error(), err
	}

	log.Debug().Msgf("[Get K8sCluster requested action] %s", action)
	if action == "continue" {
		log.Debug().Msg("[continue K8sCluster provisioning]")
		key := common.GenK8sClusterKey(nsId, k8sClusterId)
		holdingK8sClusterMap.Store(key, action)

		return "Continue the holding K8sCluster", nil
	} else if action == "withdraw" {
		log.Debug().Msg("[withdraw K8sCluster provisioning]")
		key := common.GenK8sClusterKey(nsId, k8sClusterId)
		holdingK8sClusterMap.Store(key, action)

		return "Withdraw the holding K8sCluster", nil
	} else {
		return "", fmt.Errorf("%s not supported", action)
	}
}

func createK8sClusterInfo(nsId string, tbK8sCInfo model.K8sClusterInfo) error {
	log.Debug().Msgf("[Create K8sClusterInfo] %s", tbK8sCInfo.Id)

	k8sClusterId := tbK8sCInfo.Id
	k := common.GenK8sClusterKey(nsId, k8sClusterId)
	_, exists, err := kvstore.GetKv(k)
	if err != nil {
		err := fmt.Errorf("failed to create K8sClusterInfo(%s): %v", k8sClusterId, err)
		return err
	}

	if exists {
		err := fmt.Errorf("failed to create K8sClusterInfo(%s): already exists", k8sClusterId)
		return err
	}

	val, err := json.Marshal(&tbK8sCInfo)
	if err != nil {
		err := fmt.Errorf("failed to create K8sClusterInfo(%s): %v", k8sClusterId, err)
		return err
	}

	err = kvstore.Put(k, string(val))
	if err != nil {
		err := fmt.Errorf("failed to create K8sClusterInfo(%s): %v", k8sClusterId, err)
		return err
	}

	return nil
}

func getK8sClusterInfo(nsId, k8sClusterId string) (*model.K8sClusterInfo, error) {
	//log.Debug().Msg("[Get K8sClusterInfo] " + k8sClusterId)

	emptyObj := &model.K8sClusterInfo{}

	k := common.GenK8sClusterKey(nsId, k8sClusterId)
	kv, exists, err := kvstore.GetKv(k)
	if err != nil {
		err := fmt.Errorf("failed to get K8sClusterInfo(%s): %v", k8sClusterId, err)
		return emptyObj, err
	}

	tbK8sCInfo := &model.K8sClusterInfo{}
	if !exists {
		err := fmt.Errorf("failed to get K8sClusterInfo(%s): empty keyvalue", k8sClusterId)
		return emptyObj, err
	}

	err = json.Unmarshal([]byte(kv.Value), tbK8sCInfo)
	if err != nil {
		err := fmt.Errorf("failed to get K8sClusterInfo(%s): %v", k8sClusterId, err)
		return emptyObj, err
	}

	return tbK8sCInfo, nil
}

// k8sClusterInfoMutex keeps storeK8sClusterInfo from writing back a record deleted concurrently
var k8sClusterInfoMutex sync.Mutex

// storeK8sClusterInfo is func to update K8sClusterInfo
func storeK8sClusterInfo(nsId string, newTbK8sCInfo *model.K8sClusterInfo) {
	k8sClusterId := newTbK8sCInfo.Id

	k := common.GenK8sClusterKey(nsId, k8sClusterId)

	k8sClusterInfoMutex.Lock()
	defer k8sClusterInfoMutex.Unlock()

	// Check existence of the key. If no key, no update.
	kv, exists, err := kvstore.GetKv(k)
	if !exists || err != nil {
		return
	}

	oldTbK8sCInfo := &model.K8sClusterInfo{}
	json.Unmarshal([]byte(kv.Value), oldTbK8sCInfo)

	// Storage is owned by the storage APIs (updateK8sClusterStorage); keep the stored value so a
	// caller holding an older copy cannot overwrite a storage state recorded in the meantime.
	newTbK8sCInfo.Storage = oldTbK8sCInfo.Storage

	if !reflect.DeepEqual(oldTbK8sCInfo, newTbK8sCInfo) {
		val, _ := json.Marshal(newTbK8sCInfo)
		err = kvstore.Put(k, string(val))
		if err != nil {
			err := fmt.Errorf("failed to update K8sClusterInfo(%s): %v", k8sClusterId, err)
			log.Err(err).Msgf("nsId=%s", nsId)
		}
	}
}

// deleteK8sClusterInfo is func to delete K8sClusterInfo
func deleteK8sClusterInfo(nsId, k8sClusterId string) error {
	log.Debug().Msg("[Delete K8sClusterInfo] " + k8sClusterId)

	// Get cluster info for UID (needed for label deletion)
	k8sInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Warn().Err(err).Msgf("K8sClusterInfo not found for %s, continuing with deletion", k8sClusterId)
	}

	// Delete cluster data from kvstore
	k := common.GenK8sClusterKey(nsId, k8sClusterId)
	k8sClusterInfoMutex.Lock()
	err = kvstore.Delete(k)
	k8sClusterInfoMutex.Unlock()
	if err != nil {
		return fmt.Errorf("failed to delete K8sClusterInfo(%s): %v", k8sClusterId, err)
	}

	// Delete associated label
	if k8sInfo != nil && k8sInfo.Uid != "" {
		if labelErr := label.DeleteLabelObject(model.StrK8s, k8sInfo.Uid); labelErr != nil {
			log.Warn().Err(labelErr).Msgf("Failed to delete label for K8sCluster(%s)", k8sClusterId)
		}
	}

	return nil
}

// CreateK8sCluster create a k8s cluster
func CreateK8sCluster(ctx context.Context, nsId string, req *model.K8sClusterReq, option string, skipVersionCheck bool) (*model.K8sClusterInfo, error) {
	log.Info().Msg("CreateK8sCluster")

	emptyObj := &model.K8sClusterInfo{}

	k8sClusterId := req.Name

	err := validate.Struct(req)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
			return emptyObj, err
		}

		return emptyObj, err
	}

	for i := range req.K8sNodeGroupList {
		if err := normalizeK8sNodeGroupOnAutoScaling(&req.K8sNodeGroupList[i]); err != nil {
			log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
			return emptyObj, err
		}
	}

	// The optional storage option is validated up front (a bad storage type is a request error),
	// but a later storage preparation failure never fails the cluster creation.
	if err := ValidateK8sClusterStorageReq(req.Storage); err != nil {
		log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	check, err := CheckK8sCluster(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	if check {
		err := fmt.Errorf("%s already exists", k8sClusterId)
		log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	/*
	 * Check for K8sCluster Enablement from K8sClusterSetting
	 */
	err = checkK8sClusterEnablement(req.ConnectionName)
	if err != nil {
		log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	uid := common.GenUid()
	connConfig, err := common.GetConnConfig(req.ConnectionName)
	if err != nil {
		err := fmt.Errorf("Cannot retrieve ConnectionConfig: %s", err.Error())
		log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	tbK8sCInfo := &model.K8sClusterInfo{
		ResourceType:     model.StrK8s,
		Id:               k8sClusterId,
		Uid:              uid,
		Name:             k8sClusterId,
		ConnectionName:   req.ConnectionName,
		ConnectionConfig: connConfig,
		Description:      req.Description,
		Label:            req.Label,
		SystemLabel:      req.SystemLabel,
		Network: model.K8sClusterNetworkInfo{
			VNetId:           req.VNetId,
			SubnetIds:        req.SubnetIds,
			SecurityGroupIds: req.SecurityGroupIds,
		},
	}
	fillK8sNodeGroupInfoListFromK8sNodeGroupReqList(&tbK8sCInfo.K8sNodeGroupList, &req.K8sNodeGroupList)

	// Mark the first node group as initial for CSPs where the initial node group
	// is lifecycle-bound to the cluster and cannot be deleted independently.
	if managed, _ := common.GetK8sInitialNodeGroupManagedByCluster(connConfig.ProviderName); managed {
		if len(tbK8sCInfo.K8sNodeGroupList) > 0 {
			tbK8sCInfo.K8sNodeGroupList[0].IsInitialNodeGroup = true
		}
	}

	err = createK8sClusterInfo(nsId, *tbK8sCInfo)
	if err != nil {
		log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	var createErr error
	defer func() {
		if createErr != nil {
			log.Err(createErr).Msgf("Failed to Create a K8sCluster(%s), cleaning up", k8sClusterId)

			if tbK8sCInfo != nil {
				err := deleteK8sClusterInfo(nsId, k8sClusterId)
				if err != nil {
					log.Err(err).Msgf("Failed to delete K8sClusterInfo: %s", k8sClusterId)
				}
			}
		}
	}()

	// hold option will hold the K8sCluster creation process until the user releases it.
	if option == "hold" {
		key := common.GenK8sClusterKey(nsId, k8sClusterId)
		holdingK8sClusterMap.Store(key, "holding")
		for {
			value, ok := holdingK8sClusterMap.Load(key)
			if !ok {
				break
			}
			if value == "continue" {
				holdingK8sClusterMap.Delete(key)
				break
			} else if value == "withdraw" {
				holdingK8sClusterMap.Delete(key)
				DeleteK8sCluster(nsId, k8sClusterId, "force")
				createErr = fmt.Errorf("Withdrawed K8sCluster creation")
				log.Error().Err(err).Msg("")
				return nil, createErr
			}

			log.Info().Msgf("K8sCluster: %s (holding)", key)
			time.Sleep(5 * time.Second)
		}
		option = "create"
	}

	// Validate
	createErr = validateAtCreateK8sCluster(req, skipVersionCheck)
	if createErr != nil {
		log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
		return emptyObj, createErr
	}

	// Build RequestBody for model.SpiderClusterReq{}
	spVersion := req.Version

	var spVPCName string
	spVPCName, createErr = GetCspResourceName(nsId, model.StrVNet, req.VNetId)
	if spVPCName == "" || createErr != nil {
		return emptyObj, createErr
	}

	var tmpInf any
	tmpInf, createErr = GetResource(nsId, model.StrVNet, req.VNetId)
	if createErr != nil {
		return emptyObj, createErr
	}
	tbVNetInfo := model.VNetInfo{}
	createErr = common.CopySrcToDest(&tmpInf, &tbVNetInfo)
	if createErr != nil {
		return emptyObj, createErr
	}

	var spSnName string
	var spSubnetNames []string

	for _, v := range req.SubnetIds {
		found := false
		for _, w := range tbVNetInfo.SubnetInfoList {
			if v == w.Name {
				spSnName = w.CspResourceName
				found = true
				break
			}
		}

		if found == true {
			spSubnetNames = append(spSubnetNames, spSnName)

			var k8sRequiredSubnetCount int
			k8sRequiredSubnetCount, createErr = common.GetK8sRequiredSubnetCount(connConfig.ProviderName)
			if createErr != nil {
				return emptyObj, createErr
			}

			if k8sRequiredSubnetCount <= len(spSubnetNames) {
				break
			}
		}
	}
	if len(spSubnetNames) == 0 {
		createErr = fmt.Errorf("no valid subnets in vnet(%s)", req.VNetId)
		return emptyObj, createErr
	}

	var spSecurityGroupNames []string
	for _, v := range req.SecurityGroupIds {
		var spSgName string
		spSgName, createErr = GetCspResourceName(nsId, model.StrSecurityGroup, v)
		if spSgName == "" || createErr != nil {
			return emptyObj, createErr
		}

		spSecurityGroupNames = append(spSecurityGroupNames, spSgName)
	}

	// Check if node image designation is supported by the CSP
	nodeImageDesignation, createErr := common.GetK8sNodeImageDesignation(connConfig.ProviderName)
	if createErr != nil {
		log.Err(createErr).Msgf("Failed to Get Node Image Designation setting")
		return emptyObj, createErr
	}

	var spNodeGroupList []model.SpiderNodeGroupReqInfo
	for _, v := range req.K8sNodeGroupList {
		spName := v.Name
		createErr = common.CheckString(spName)
		if createErr != nil {
			return emptyObj, createErr
		}

		spImgName := "" // Some CSPs do not require ImageName for creating a k8s cluster
		if !nodeImageDesignation {
			// CSP does not support image designation (e.g., Azure, NCP)
			if v.ImageId != "" && v.ImageId != "default" {
				log.Warn().Msgf("Provider(%s) does not support image designation. ImageId(%s) will be ignored.",
					connConfig.ProviderName, v.ImageId)
			}
			spImgName = "" // Always empty for CSPs that don't support image designation
		} else {
			// CSP supports image designation (e.g., AWS, GCP, Alibaba, NHN, Tencent)
			if v.ImageId == "" || v.ImageId == "default" {
				// Leave empty; the Spider driver will apply its own default for the given provider.
				spImgName = ""
			} else {
				spImgName, err = GetCspResourceName(nsId, model.StrImage, v.ImageId)
				if spImgName == "" || err != nil {
					log.Warn().Msgf("Not found the Image %s in ns %s, find it from SystemCommonNs", v.ImageId, nsId)
					errAgg := err.Error()
					// If cannot find the resource, use common resource
					spImgName, err = GetCspResourceName(model.SystemCommonNs, model.StrImage, v.ImageId)
					if spImgName == "" || err != nil {
						errAgg += err.Error()
						createErr = fmt.Errorf("%s", errAgg)
						log.Err(createErr).Msgf("Not found the Image %s both from ns %s and SystemCommonNs", v.ImageId, nsId)
						return emptyObj, createErr
					} else {
						log.Info().Msgf("Use the ImageId %s in SystemCommonNs", spImgName)
					}
				} else {
					log.Info().Msgf("Use the Image %s in ns %s", spImgName, nsId)
				}
				// Validate: type-identifier CSPs (AWS/GCP/Alibaba/Tencent) must use a node image they accept
				if createErr = validateK8sImageForProvider(nsId, connConfig.ProviderName, v.ImageId); createErr != nil {
					return emptyObj, createErr
				}
				// Resolve provider-specific "latest image" (currently Alibaba-only)
				// right before passing the CSP image name to cb-spider, so that
				// VM creation does not break on deprecated/removed image IDs.
				spImgName = ResolveLatestCspImageNameForVMCreation(ctx, nsId, req.ConnectionName, v.ImageId, spImgName)
			}
		}

		spSpecName := ""
		spSpecName, err = GetCspResourceName(nsId, model.StrSpec, v.SpecId)
		if spSpecName == "" || err != nil {
			log.Warn().Msgf("Not found the Spec %s in ns %s, find it from SystemCommonNs", v.SpecId, nsId)
			errAgg := err.Error()
			// If cannot find resource, use common resource
			spSpecName, err = GetCspResourceName(model.SystemCommonNs, model.StrSpec, v.SpecId)
			if spSpecName == "" || err != nil {
				errAgg += err.Error()
				createErr = fmt.Errorf("%s", errAgg)
				log.Err(createErr).Msgf("Not found the Spec %s both from ns %s and SystemCommonNs", v.SpecId, nsId)
				return emptyObj, createErr
			} else {
				log.Info().Msgf("Use the SpecId %s in SystemCommonNs", spSpecName)
			}
		} else {
			log.Info().Msgf("Use the Spec %s in ns %s", spSpecName, nsId)
		}
		if createErr = common.ValidateK8sNodeSpecName(connConfig.ProviderName, spSpecName); createErr != nil {
			log.Err(createErr).Msgf("Invalid spec for K8sNodeGroup(%s)", v.Name)
			return emptyObj, createErr
		}
		if createErr = validateK8sRootDiskType(connConfig.ProviderName, connConfig.RegionDetail.RegionName, v.RootDiskType); createErr != nil {
			log.Err(createErr).Msgf("Invalid root disk for K8sNodeGroup(%s)", v.Name)
			return emptyObj, createErr
		}

		var spKpName string
		spKpName, createErr = GetCspResourceName(nsId, model.StrSSHKey, v.SshKeyId)
		if spKpName == "" || createErr != nil {
			return emptyObj, createErr
		}

		spRootDiskSize := ""
		if v.RootDiskSize > 0 {
			spRootDiskSize = strconv.Itoa(v.RootDiskSize)
		}
		spNodeGroupList = append(spNodeGroupList, model.SpiderNodeGroupReqInfo{
			Name:            spName,
			ImageName:       spImgName,
			VMSpecName:      spSpecName,
			RootDiskType:    ToCBSpiderDiskType(connConfig.ProviderName, v.RootDiskType),
			RootDiskSize:    spRootDiskSize,
			KeyPairName:     spKpName,
			OnAutoScaling:   v.OnAutoScaling,
			DesiredNodeSize: strconv.Itoa(v.DesiredNodeSize),
			MinNodeSize:     strconv.Itoa(v.MinNodeSize),
			MaxNodeSize:     strconv.Itoa(v.MaxNodeSize),
		})
	}

	requestBody := model.SpiderClusterReq{
		ConnectionName: req.ConnectionName,
		ReqInfo: model.SpiderClusterReqInfo{
			Name:               uid,
			Version:            spVersion,
			VPCName:            spVPCName,
			SubnetNames:        spSubnetNames,
			SecurityGroupNames: spSecurityGroupNames,
			NodeGroupList:      spNodeGroupList,
		},
	}

	// Randomly sleep within 20 Secs to avoid rateLimit from CSP
	//common.RandomSleep(0, 20)
	client := clientManager.NewHttpClient()
	method := "POST"
	client.SetTimeout(20 * time.Minute)

	url := model.SpiderRestUrl

	if strings.EqualFold(option, model.ActionRegister) {
		url = url + "/regcluster"
	} else { // option != "register"
		url = url + "/cluster"
	}

	var spClusterRes model.SpiderClusterRes

	_, createErr = clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spClusterRes,
		clientManager.MediumDuration,
	)

	if createErr != nil {
		return emptyObj, createErr
	}

	// Update model.K8sClusterInfo object
	updateK8sClusterInfoFromSpiderClusterInfo(tbK8sCInfo, &spClusterRes.SpiderClusterInfo)
	tbK8sCInfo.SpiderViewK8sClusterDetail = spClusterRes.SpiderClusterInfo

	if strings.EqualFold(option, model.ActionRegister) && req.CspResourceId == "" {
		tbK8sCInfo.SystemLabel = "Registered from CB-Spider resource"
		// TODO: check to handle something to register
	} else if strings.EqualFold(option, model.ActionRegister) && req.CspResourceId != "" {
		tbK8sCInfo.SystemLabel = "Registered from CSP resource"
	}

	storeK8sClusterInfo(nsId, tbK8sCInfo)

	// Store label info using CreateOrUpdateLabel
	labels := map[string]string{
		model.LabelManager:         model.StrManager,
		model.LabelNamespace:       nsId,
		model.LabelLabelType:       model.StrK8s,
		model.LabelId:              tbK8sCInfo.Id,
		model.LabelName:            tbK8sCInfo.Name,
		model.LabelUid:             tbK8sCInfo.Uid,
		model.LabelVersion:         tbK8sCInfo.Version,
		model.LabelCspResourceId:   tbK8sCInfo.CspResourceId,
		model.LabelCspResourceName: tbK8sCInfo.CspResourceName,
		model.LabelDescription:     tbK8sCInfo.Description,
		model.LabelCreatedTime:     tbK8sCInfo.CreatedTime.String(),
		model.LabelConnectionName:  tbK8sCInfo.ConnectionName,
	}
	// Add user labels (user labels override system labels if conflict)
	maps.Copy(labels, tbK8sCInfo.Label)
	k8sClusterKey := common.GenK8sClusterKey(nsId, k8sClusterId)
	labelErr := label.CreateOrUpdateLabel(ctx, model.StrK8s, uid, k8sClusterKey, labels)
	if labelErr != nil {
		// Label creation failure should not fail the entire cluster creation
		// Log the error but continue with the cluster creation
		log.Warn().Err(labelErr).Msgf("Failed to create/update labels for K8sCluster(%s), but cluster creation succeeded", k8sClusterId)
	}

	log.Info().Msgf("Successfully created K8sCluster: %s", tbK8sCInfo.Name)

	// Optional: prepare abstract storage types once the cluster and node groups are Active (async).
	if req.Storage != nil {
		startK8sStoragePreparationAfterCreate(nsId, k8sClusterId, req.Storage)
		if stored, err := getK8sClusterInfo(nsId, k8sClusterId); err == nil {
			tbK8sCInfo.Storage = stored.Storage
		}
	}
	return tbK8sCInfo, nil
}

/*
// CheckK8sNodeGroup returns the existence of the K8sNodeGroup in K8sCluster object in bool form.
func CheckK8sNodeGroup(nsId string, k8sClusterId string, k8sNodeGroupName string) (bool, error) {

	check, err := resource.CheckK8sCluster(nsId, k8sClusterId)
  if err != nil {
		log.Err(err).Msg("Failed to Check K8sNodeGroup")
		return false, err
  }

	err = common.CheckString(k8sNodeGroupName)
	if err != nil {
		log.Err(err).Msg("Failed to Check K8sNodeGroup")
		return false, err
	}

  log.Debug().Msgf("[Check K8sNodeGroup] %s:%s", k8sClusterId, k8sNodeGroupName)

	key := common.GenK8sClusterKey(nsId, k8sClusterId)

	keyValue, err := kvstore.GetKv(key)
	if err != nil {
		log.Err(err).Msg("Failed to Check K8sNodeGroup")
		return false, err
	}
	if keyValue != (kvstore.KeyValue{}) {
		return true, nil
	}
	return false, nil
}
*/

// AddK8sNodeGroup adds a K8sNodeGroup
func AddK8sNodeGroup(ctx context.Context, nsId string, k8sClusterId string, u *model.K8sNodeGroupReq) (*model.K8sClusterInfo, error) {
	log.Info().Msg("AddK8sNodeGroup")

	emptyObj := &model.K8sClusterInfo{}

	err := validate.Struct(u)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
			return emptyObj, err
		}

		return emptyObj, err
	}

	if err := normalizeK8sNodeGroupOnAutoScaling(u); err != nil {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	check, err := CheckK8sCluster(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	if !check {
		err := fmt.Errorf("not exist")
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Get model.K8sClusterInfo from kvstore
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Check for K8sCluster Enablement from ClusterSetting
	err = checkK8sClusterEnablement(tbK8sCInfo.ConnectionName)
	if err != nil {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Get connection config to check CSP capabilities
	connConfig, err := common.GetConnConfig(tbK8sCInfo.ConnectionName)
	if err != nil {
		log.Err(err).Msgf("Failed to get connection config for k8scluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Check if node image designation is supported by the CSP
	nodeImageDesignation, err := common.GetK8sNodeImageDesignation(connConfig.ProviderName)
	if err != nil {
		log.Err(err).Msgf("Failed to Get Node Image Designation setting")
		return emptyObj, err
	}

	// Validate K8sNodeGroup's Naming Rule
	if err := common.ValidateK8sNodeGroupName(connConfig.ProviderName, u.Name); err != nil {
		log.Err(err).Msgf("Invalid name for K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Build RequestBody for SpiderNodeGroupReq{}
	spName := u.Name
	err = common.CheckString(spName)
	if err != nil {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	spImgName := "" // Some CSPs do not require ImageName for creating a k8s cluster
	if !nodeImageDesignation {
		// CSP does not support image designation (e.g., Azure, NCP)
		if u.ImageId != "" && u.ImageId != "default" {
			log.Warn().Msgf("Provider(%s) does not support image designation. ImageId(%s) will be ignored.",
				connConfig.ProviderName, u.ImageId)
		}
		spImgName = "" // Always empty for CSPs that don't support image designation
	} else {
		// CSP supports image designation (e.g., AWS, GCP, Alibaba, NHN, Tencent)
		if u.ImageId == "" || u.ImageId == "default" {
			// Leave empty; the Spider driver will apply its own default for the given provider.
			spImgName = ""
		} else {
			spImgName, err = GetCspResourceName(nsId, model.StrImage, u.ImageId)
			if spImgName == "" || err != nil {
				log.Warn().Msgf("Not found the Image %s in ns %s, find it from SystemCommonNs", u.ImageId, nsId)
				errAgg := err.Error()
				// If cannot find the resource, use common resource
				spImgName, err = GetCspResourceName(model.SystemCommonNs, model.StrImage, u.ImageId)
				if spImgName == "" || err != nil {
					errAgg += err.Error()
					err = fmt.Errorf("%s", errAgg)
					log.Err(err).Msgf("Not found the Image %s both from ns %s and SystemCommonNs", u.ImageId, nsId)
					log.Err(err).Msgf("Failed to Add K8sNodeGroup to K8sCluster(%s)", k8sClusterId)
					return emptyObj, err
				} else {
					log.Info().Msgf("Use the ImageId %s in SystemCommonNs", spImgName)
				}
			} else {
				log.Info().Msgf("Use the Image %s in ns %s", spImgName, nsId)
			}
			// Validate: type-identifier CSPs (AWS/GCP/Alibaba/Tencent) must use a node image they accept
			if err = validateK8sImageForProvider(nsId, connConfig.ProviderName, u.ImageId); err != nil {
				return emptyObj, err
			}
			// K8s node pools use CSP-specific image_type aliases (e.g. Alibaba "AliyunLinux3"),
			// not ECS/VM image IDs. ResolveLatestCspImageNameForVMCreation converts the alias to
			// an ECS ID that ACK rejects with "does not support cgroup v2". Pass the original
			// user-specified ImageId directly so Spider can route it correctly via image_type.
			spImgName = u.ImageId
		}
	}

	spSpecName := ""
	spSpecName, err = GetCspResourceName(nsId, model.StrSpec, u.SpecId)
	if spSpecName == "" || err != nil {
		log.Warn().Msgf("Not found the Spec %s in ns %s, find it from SystemCommonNs", u.SpecId, nsId)
		errAgg := err.Error()
		// If cannot find resource, use common resource
		spSpecName, err = GetCspResourceName(model.SystemCommonNs, model.StrSpec, u.SpecId)
		if spSpecName == "" || err != nil {
			errAgg += err.Error()
			err = fmt.Errorf("%s", errAgg)
			log.Err(err).Msgf("Not found the Spec %s both from ns %s and SystemCommonNs", u.SpecId, nsId)
			log.Err(err).Msgf("Failed to Create a K8sCluster(%s)", k8sClusterId)
			return emptyObj, err
		} else {
			log.Info().Msgf("Use the SpecId %s in SystemCommonNs", spSpecName)
		}
	} else {
		log.Info().Msgf("Use the Spec %s in ns %s", spSpecName, nsId)
	}
	if err = common.ValidateK8sNodeSpecName(connConfig.ProviderName, spSpecName); err != nil {
		log.Err(err).Msgf("Invalid spec for K8sNodeGroup(%s)", u.Name)
		return emptyObj, err
	}
	if err = validateK8sRootDiskType(connConfig.ProviderName, connConfig.RegionDetail.RegionName, u.RootDiskType); err != nil {
		log.Err(err).Msgf("Invalid root disk for K8sNodeGroup(%s)", u.Name)
		return emptyObj, err
	}

	spKpName, err := GetCspResourceName(nsId, model.StrSSHKey, u.SshKeyId)
	if spKpName == "" {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Update K8sClusterInfo.K8NodeGroupList - Add new nodegroup to existing list
	var tbK8sNGReqList []model.K8sNodeGroupReq
	tbK8sNGReqList = append(tbK8sNGReqList, *u)

	// Create new nodegroup info and append to existing list
	var newK8sNodeGroupInfoList []model.K8sNodeGroupInfo
	newK8sNodeGroupInfoList = append(newK8sNodeGroupInfoList, tbK8sCInfo.K8sNodeGroupList...)

	// Add the new nodegroup
	tbK8sNGInfo := model.K8sNodeGroupInfo{}
	fillK8sNodeGroupInfoFromK8sNodeGroupReq(&tbK8sNGInfo, u)
	newK8sNodeGroupInfoList = append(newK8sNodeGroupInfoList, tbK8sNGInfo)

	// Update the cluster's nodegroup list
	tbK8sCInfo.K8sNodeGroupList = newK8sNodeGroupInfoList

	spRootDiskSize := ""
	if u.RootDiskSize > 0 {
		spRootDiskSize = strconv.Itoa(u.RootDiskSize)
	}
	requestBody := model.SpiderNodeGroupReq{
		ConnectionName: tbK8sCInfo.ConnectionName,
		ReqInfo: model.SpiderNodeGroupReqInfo{
			Name:         spName,
			ImageName:    spImgName,
			VMSpecName:   spSpecName,
			RootDiskType: ToCBSpiderDiskType(connConfig.ProviderName, u.RootDiskType),
			RootDiskSize: spRootDiskSize,
			KeyPairName:  spKpName,

			// autoscale config.
			OnAutoScaling:   u.OnAutoScaling,
			DesiredNodeSize: strconv.Itoa(u.DesiredNodeSize),
			MinNodeSize:     strconv.Itoa(u.MinNodeSize),
			MaxNodeSize:     strconv.Itoa(u.MaxNodeSize),
		},
	}

	client := clientManager.NewHttpClient()
	method := "POST"
	client.SetTimeout(20 * time.Minute)

	url := model.SpiderRestUrl + "/cluster/" + tbK8sCInfo.CspResourceName + "/nodegroup"

	var spClusterRes model.SpiderClusterRes

	_, err = clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spClusterRes,
		clientManager.MediumDuration,
	)

	if err != nil {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Update/Get model.K8sClusterInfo object to/from kvstore
	updateK8sClusterInfoFromSpiderClusterInfo(tbK8sCInfo, &spClusterRes.SpiderClusterInfo)
	tbK8sCInfo.SpiderViewK8sClusterDetail = spClusterRes.SpiderClusterInfo
	storeK8sClusterInfo(nsId, tbK8sCInfo)

	storedTbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Add K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	return storedTbK8sCInfo, nil
}

// RemoveK8sNodeGroup removes a specified NodeGroup
// ErrK8sNodeGroupNotFound reports a node group that the K8sCluster does not record.
var ErrK8sNodeGroupNotFound = errors.New("k8s node group not found")

func RemoveK8sNodeGroup(nsId, k8sClusterId, k8sNodeGroupName, option string) (bool, error) {
	log.Info().Msg("RemoveK8sNodeGroup")

	check, err := CheckK8sCluster(nsId, k8sClusterId)

	if err != nil {
		log.Err(err).Msgf("Failed to Remove K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return false, err
	}

	if !check {
		err := fmt.Errorf("not exist")
		log.Err(err).Msgf("Failed to Remove K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return false, err
	}

	// Get model.K8sClusterInfo from kvstore
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Remove K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return false, err
	}

	// Reject a name the cluster does not record, so an unknown node group is reported as
	// not found rather than as a server error. option=force still goes through so that a
	// stale node group record outside this cluster's list can be cleaned up.
	if option != "force" {
		found := false
		for _, ng := range tbK8sCInfo.K8sNodeGroupList {
			if ng.Name == k8sNodeGroupName {
				found = true
				break
			}
		}
		if !found {
			err := fmt.Errorf("%w: '%s' in K8sCluster '%s'", ErrK8sNodeGroupNotFound, k8sNodeGroupName, k8sClusterId)
			log.Err(err).Msgf("Failed to Remove K8sNodeGroup(k8scluster=%s)", k8sClusterId)
			return false, err
		}
	}

	// Protect initial node group from independent deletion for CSPs where it is
	// lifecycle-bound to the cluster (e.g., Alibaba ACK, Tencent TKE).
	if ngConnConfig, connErr := common.GetConnConfig(tbK8sCInfo.ConnectionName); connErr == nil {
		if managed, _ := common.GetK8sInitialNodeGroupManagedByCluster(ngConnConfig.ProviderName); managed {
			for _, ng := range tbK8sCInfo.K8sNodeGroupList {
				if ng.Name == k8sNodeGroupName && ng.IsInitialNodeGroup {
					return false, fmt.Errorf(
						"node group '%s' is the initial node group of cluster '%s' and cannot be deleted independently for provider '%s'. Delete the cluster to remove it",
						k8sNodeGroupName, k8sClusterId, ngConnConfig.ProviderName,
					)
				}
			}
		}
	}

	// Create Request body for RemoveK8sNodeGroup of CB-Spider
	type JsonTemplate struct {
		ConnectionName string
	}
	requestBody := JsonTemplate{
		ConnectionName: tbK8sCInfo.ConnectionName,
	}

	client := clientManager.NewHttpClient()
	url := model.SpiderRestUrl + "/cluster/" + tbK8sCInfo.CspResourceName + "/nodegroup/" + k8sNodeGroupName
	if option == "force" {
		url += "?force=true"
	}
	method := "DELETE"
	client.SetTimeout(10 * time.Minute)

	var ifRes any
	_, err = clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&ifRes,
		clientManager.VeryShortDuration,
	)

	if err != nil {
		log.Err(err).Msgf("Failed to Remove K8sNodeGroup(k8scluster=%s)", k8sClusterId)
		return false, err
	}

	if ifRes != nil {
		if mapRes, ok := ifRes.(map[string]any); ok {
			result := mapRes["Result"]
			if result == "true" {
				// Successfully removed from CSP, now update local cluster info
				err = removeNodeGroupFromLocalClusterInfo(nsId, k8sClusterId, k8sNodeGroupName)
				if err != nil {
					log.Warn().Err(err).Msgf("NodeGroup removed from CSP but failed to update local cluster info")
				}
				return true, nil
			}
		}
	}

	return false, nil
}

// SetK8sNodeGroupAutoscaling set NodeGroup's Autoscaling On/Off
func SetK8sNodeGroupAutoscaling(nsId string, k8sClusterId string, k8sNodeGroupName string, u *model.SetK8sNodeGroupAutoscalingReq) (*model.SetK8sNodeGroupAutoscalingRes, error) {
	log.Info().Msg("SetK8sNodeGroupAutoscaling")

	emptyObj := &model.SetK8sNodeGroupAutoscalingRes{}

	check, err := CheckK8sCluster(nsId, k8sClusterId)

	if err != nil {
		log.Err(err).Msgf("Failed to Set K8sNodeGroup Autoscaling(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	if !check {
		err := fmt.Errorf("not exist")
		log.Err(err).Msgf("Failed to Set K8sNodeGroup Autoscaling(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	err = common.CheckString(k8sNodeGroupName)
	if err != nil {
		log.Err(err).Msgf("Failed to Set K8sNodeGroup Autoscaling(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Get model.K8sClusterInfo from kvstore
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Set K8sNodeGroup Autoscaling(k8scluster=%s)", k8sClusterId)
		log.Err(err).Msg("")
		return emptyObj, err
	}

	// Find the specific nodegroup
	var tbK8sNGInfo *model.K8sNodeGroupInfo = nil
	for i := range tbK8sCInfo.K8sNodeGroupList {
		if tbK8sCInfo.K8sNodeGroupList[i].Name == k8sNodeGroupName {
			tbK8sNGInfo = &tbK8sCInfo.K8sNodeGroupList[i]
			break
		}
	}
	if tbK8sNGInfo == nil {
		err = fmt.Errorf("failed to find the K8sNodeGroup(%s)", k8sNodeGroupName)
		log.Err(err).Msgf("Failed to Set K8sNodeGroup Autoscaling(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Create Request body for SetAutoScaling of CB-Spider
	requestBody := model.SpiderSetAutoscalingReq{
		ConnectionName: tbK8sCInfo.ConnectionName,
		ReqInfo: model.SpiderSetAutoscalingReqInfo{
			OnAutoScaling: u.OnAutoScaling,
		},
	}

	client := clientManager.NewHttpClient()
	url := model.SpiderRestUrl + "/cluster/" + tbK8sCInfo.CspResourceName + "/nodegroup/" + k8sNodeGroupName + "/onautoscaling"
	method := "PUT"

	var spSetAutoscalingRes model.SpiderSetAutoscalingRes
	_, err = clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spSetAutoscalingRes,
		clientManager.VeryShortDuration,
	)

	if err != nil {
		log.Err(err).Msgf("Failed to Set K8sNodeGroup Autoscaling(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	tbK8sSetAutoscalingRes := &model.SetK8sNodeGroupAutoscalingRes{
		Result: spSetAutoscalingRes.Result,
	}

	// if request is applied, update tbK8sNGInfo.OnAutoScaling
	bResult, _ := strconv.ParseBool(spSetAutoscalingRes.Result)
	if bResult == true {
		tbK8sNGInfo.OnAutoScaling, _ = strconv.ParseBool(u.OnAutoScaling)
		storeK8sClusterInfo(nsId, tbK8sCInfo)
	}

	return tbK8sSetAutoscalingRes, nil
}

// ChangeK8sNodeGroupAutoscaleSize change NodeGroup's Autoscaling Size
func ChangeK8sNodeGroupAutoscaleSize(nsId string, k8sClusterId string, k8sNodeGroupName string, u *model.ChangeK8sNodeGroupAutoscaleSizeReq) (*model.ChangeK8sNodeGroupAutoscaleSizeRes, error) {
	log.Info().Msg("ChangeK8sNodeGroupAutoscaleSize")

	emptyObj := &model.ChangeK8sNodeGroupAutoscaleSizeRes{}

	check, err := CheckK8sCluster(nsId, k8sClusterId)

	if err != nil {
		log.Err(err).Msgf("Failed to Change K8sNodeGroup AutoscaleSize(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	if !check {
		err := fmt.Errorf("not exist")
		log.Err(err).Msgf("Failed to Change K8sNodeGroup AutoscaleSize(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	err = common.CheckString(k8sNodeGroupName)
	if err != nil {
		log.Err(err).Msgf("Failed to Change K8sNodeGroup AutoscaleSize(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Get model.K8sClusterInfo from kvstore
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Change K8sNodeGroup AutoscaleSize(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	// Find the specific nodegroup
	var tbK8sNGInfo *model.K8sNodeGroupInfo = nil
	for i := range tbK8sCInfo.K8sNodeGroupList {
		if tbK8sCInfo.K8sNodeGroupList[i].Name == k8sNodeGroupName {
			tbK8sNGInfo = &tbK8sCInfo.K8sNodeGroupList[i]
			break
		}
	}
	if tbK8sNGInfo == nil {
		err = fmt.Errorf("failed to find the K8sNodeGroup(%s)", k8sNodeGroupName)
		log.Err(err).Msgf("Failed to Change K8sNodeGroup AutoscaleSize(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	requestBody := model.SpiderChangeAutoscaleSizeReq{
		ConnectionName: tbK8sCInfo.ConnectionName,
		ReqInfo: model.SpiderChangeAutoscaleSizeReqInfo{
			DesiredNodeSize: strconv.Itoa(u.DesiredNodeSize),
			MinNodeSize:     strconv.Itoa(u.MinNodeSize),
			MaxNodeSize:     strconv.Itoa(u.MaxNodeSize),
		},
	}

	client := clientManager.NewHttpClient()
	url := model.SpiderRestUrl + "/cluster/" + tbK8sCInfo.CspResourceName + "/nodegroup/" + k8sNodeGroupName + "/autoscalesize"
	method := "PUT"

	var spChangeAutoscaleSizeRes model.SpiderChangeAutoscaleSizeRes
	_, err = clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spChangeAutoscaleSizeRes,
		clientManager.VeryShortDuration,
	)

	if err != nil {
		log.Err(err).Msgf("Failed to Change K8sNodeGroup AutoscaleSize(k8scluster=%s)", k8sClusterId)
		return emptyObj, err
	}

	updateK8sNodeGroupInfoFromSpiderNodeGroupInfo(tbK8sNGInfo, &spChangeAutoscaleSizeRes.SpiderNodeGroupInfo)
	storeK8sClusterInfo(nsId, tbK8sCInfo)

	tbK8sCAutoscaleSizeRes := &model.ChangeK8sNodeGroupAutoscaleSizeRes{
		K8sNodeGroupInfo: *tbK8sNGInfo,
	}

	return tbK8sCAutoscaleSizeRes, nil
}

// GetK8sCluster retrives a k8s cluster information
func GetK8sCluster(nsId string, k8sClusterId string) (*model.K8sClusterInfo, error) {
	//log.Debug().Msg("[Get K8sCluster] " + k8sClusterId)

	emptyObj := &model.K8sClusterInfo{}

	check, err := CheckK8sCluster(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Get K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	if !check {
		err := fmt.Errorf("not exist")
		log.Err(err).Msgf("Failed to Get K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Get model.K8sClusterInfo from kvstore
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Get K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// CspResourceName is assigned only after the spider cluster creation call returns.
	// If it is still empty the cluster is being provisioned — return stored info as-is
	// rather than calling spider with an empty name, which would hit the list endpoint.
	if tbK8sCInfo.CspResourceName == "" {
		log.Debug().Msgf("K8sCluster(%s) CspResourceName not yet assigned (still provisioning), returning stored info", k8sClusterId)
		// Add label info when available (keeps response consistent with the normal GetK8sCluster path).
		if labelInfo, labelErr := label.GetLabels(model.StrK8s, tbK8sCInfo.Uid); labelErr == nil && labelInfo.Labels != nil {
			tbK8sCInfo.Label = labelInfo.Labels
		}
		return tbK8sCInfo, nil
	}

	// Update model.K8sClusterInfo from CB-Spider
	client := clientManager.NewHttpClient()
	client.SetTimeout(10 * time.Minute)
	url := model.SpiderRestUrl + "/cluster/" + tbK8sCInfo.CspResourceName
	method := "GET"

	// Create Request body for GetK8sCluster of CB-Spider
	type JsonTemplate struct {
		ConnectionName string
	}
	requestBody := JsonTemplate{
		ConnectionName: tbK8sCInfo.ConnectionName,
	}

	var spClusterRes model.SpiderClusterRes
	_, err = clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spClusterRes,
		clientManager.MediumDuration,
	)

	if err != nil {
		log.Err(err).Msgf("Failed to Get K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Update/Get model.K8sClusterInfo object to/from kvstore
	updateK8sClusterInfoFromSpiderClusterInfo(tbK8sCInfo, &spClusterRes.SpiderClusterInfo)
	tbK8sCInfo.SpiderViewK8sClusterDetail = spClusterRes.SpiderClusterInfo
	storeK8sClusterInfo(nsId, tbK8sCInfo)

	storedTbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Get K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// add label info (labels already include user labels merged at creation time)
	labelInfo, err := label.GetLabels(model.StrK8s, storedTbK8sCInfo.Uid)
	if err != nil {
		log.Err(err).Msgf("Failed to Get K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}
	storedTbK8sCInfo.Label = labelInfo.Labels

	return storedTbK8sCInfo, nil
}

// fetchSpiderClusterToken calls the token API and returns the ExecCredential response.
// It takes cspResourceName and connectionName directly to avoid a redundant kvstore lookup.
func fetchSpiderClusterToken(cspResourceName, connectionName string) (*model.K8sClusterTokenResponse, error) {
	client := clientManager.NewHttpClient()
	client.SetTimeout(30 * time.Second)
	// Explicitly escape cspResourceName and connectionName, as they may contain special characters
	spiderUrl := fmt.Sprintf("%s/cluster/%s/token?ConnectionName=%s",
		model.SpiderRestUrl,
		url.PathEscape(cspResourceName),
		url.QueryEscape(connectionName),
	)

	// Pass cacheDuration=0 to always fetch a fresh token (tokens are short-lived credentials).
	requestBody := clientManager.NoBody
	var execCred model.ExecCredential
	_, err := clientManager.ExecuteHttpRequest(
		client,
		"GET",
		spiderUrl,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&execCred,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get token from CB-Spider (cluster=%s): %w", cspResourceName, err)
	}

	// Guard against HTTP 200 with an empty token (e.g., unsupported CSP).
	if execCred.Status.Token == "" {
		return nil, fmt.Errorf("CB-Spider returned empty token for cluster(%s)", cspResourceName)
	}

	tokenRes := model.K8sClusterTokenResponse{ExecCredential: execCred}
	return &tokenRes, nil
}

// GetK8sClusterToken resolves nsId/k8sClusterId to CspResourceName/ConnectionName and returns an access token.
func GetK8sClusterToken(nsId string, k8sClusterId string) (*model.K8sClusterTokenResponse, error) {
	log.Info().Msgf("GetK8sClusterToken: nsId=%s, k8sClusterId=%s", nsId, k8sClusterId)

	check, err := CheckK8sCluster(nsId, k8sClusterId)
	if err != nil {
		return nil, fmt.Errorf("failed to check K8sCluster(%s): %w", k8sClusterId, err)
	}
	if !check {
		return nil, fmt.Errorf("K8sCluster(%s) not found", k8sClusterId)
	}

	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		return nil, fmt.Errorf("failed to get K8sCluster info(%s): %w", k8sClusterId, err)
	}

	return fetchSpiderClusterToken(tbK8sCInfo.CspResourceName, tbK8sCInfo.ConnectionName)
}

// fetchSpiderClusterKubeconfig calls Spider's kubeconfig query API with KubeconfigType=native
// and returns the CSP native kubeconfig YAML string.
func fetchSpiderClusterKubeconfig(cspResourceName, connectionName string) (*model.K8sClusterKubeconfigResponse, error) {
	client := clientManager.NewHttpClient()
	client.SetTimeout(30 * time.Second)

	spiderUrl := fmt.Sprintf("%s/cluster/%s?KubeconfigType=native",
		model.SpiderRestUrl,
		url.PathEscape(cspResourceName),
	)

	type JsonTemplate struct {
		ConnectionName string
	}
	requestBody := JsonTemplate{
		ConnectionName: connectionName,
	}

	var spClusterRes model.SpiderClusterRes
	_, err := clientManager.ExecuteHttpRequest(
		client,
		"GET",
		spiderUrl,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spClusterRes,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get native kubeconfig from CB-Spider (cluster=%s): %w", cspResourceName, err)
	}

	kubeconfig := spClusterRes.AccessInfo.Kubeconfig
	if kubeconfig == "" {
		return nil, fmt.Errorf("CB-Spider returned empty kubeconfig for cluster(%s)", cspResourceName)
	}

	return &model.K8sClusterKubeconfigResponse{Kubeconfig: kubeconfig}, nil
}

// GetK8sClusterKubeconfig resolves nsId/k8sClusterId and returns a CSP native kubeconfig.
func GetK8sClusterKubeconfig(nsId string, k8sClusterId string) (*model.K8sClusterKubeconfigResponse, error) {
	log.Info().Msgf("GetK8sClusterKubeconfig: nsId=%s, k8sClusterId=%s", nsId, k8sClusterId)

	check, err := CheckK8sCluster(nsId, k8sClusterId)
	if err != nil {
		return nil, fmt.Errorf("failed to check K8sCluster(%s): %w", k8sClusterId, err)
	}
	if !check {
		return nil, fmt.Errorf("K8sCluster(%s) not found", k8sClusterId)
	}

	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		return nil, fmt.Errorf("failed to get K8sCluster info(%s): %w", k8sClusterId, err)
	}

	return fetchSpiderClusterKubeconfig(tbK8sCInfo.CspResourceName, tbK8sCInfo.ConnectionName)
}

// CheckK8sCluster returns the existence of the TB K8sCluster object in bool form.
func CheckK8sCluster(nsId string, k8sClusterId string) (bool, error) {

	// Check parameters' emptiness
	if nsId == "" {
		err := fmt.Errorf("nsId given is empty.")
		return false, err
	} else if k8sClusterId == "" {
		err := fmt.Errorf("k8sClusterId given is empty.")
		return false, err
	}

	err := common.CheckString(nsId)
	if err != nil {
		log.Err(err).Msg("Failed to Check K8sCluster")
		return false, err
	}

	err = common.CheckString(k8sClusterId)
	if err != nil {
		log.Err(err).Msg("Failed to Check K8sCluster")
		return false, err
	}

	//log.Debug().Msg("[Check K8sCluster] " + k8sClusterId)

	key := common.GenK8sClusterKey(nsId, k8sClusterId)

	_, exists, err := kvstore.GetKv(key)
	if err != nil {
		log.Err(err).Msg("Failed to Check K8sCluster")
		return false, err
	}
	if exists {
		return true, nil
	}
	return false, nil
}

// ListK8sClusterId returns the list of TB K8sCluster object IDs of given nsId
func ListK8sClusterId(nsId string) ([]string, error) {

	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}

	// cluster ids are the names directly under /ns/{nsId}/k8scluster/ that have a record
	children, err := kvstore.GetChildList(fmt.Sprintf("/ns/%s/k8scluster/", nsId))
	if err != nil {
		log.Error().Err(err).Msg("Failed to Get K8sClusterId List")
		return nil, err
	}

	var k8sClusterIds []string
	for _, c := range children {
		if c.HasRecord {
			k8sClusterIds = append(k8sClusterIds, c.Name)
		}
	}

	return k8sClusterIds, nil
}

// ListK8sCluster returns the list of TB K8sCluster objects of given nsId
func ListK8sCluster(nsId string, filterKey string, filterVal string) (any, error) {
	// log.Info().Msg("ListK8sCluster")

	k8sIdList, err := ListK8sClusterId(nsId)
	if err != nil {
		log.Err(err).Msg("Failed to List K8sCluster")
		return nil, err
	}

	tbK8sCInfoList := []model.K8sClusterInfo{}

	for _, id := range k8sIdList {
		k := common.GenK8sClusterKey(nsId, id)
		kv, exists, err := kvstore.GetKv(k)
		if err != nil {
			log.Error().Err(err).Msg("")
		}

		if !exists {
			// Deleted after the ID list was taken (e.g. a concurrent DELETE); skip it
			// instead of failing the whole list.
			log.Debug().Msgf("%s disappeared while listing K8sClusters, skipping", k)
			continue
		}

		storedTbK8sCInfo := model.K8sClusterInfo{}
		err = json.Unmarshal([]byte(kv.Value), &storedTbK8sCInfo)
		if err != nil {
			log.Err(err).Msg("Failed to List K8sCluster")
			return nil, err
		}
		// Check the JSON body includes both filterKey and filterVal strings. (assume key and value)
		if filterKey != "" {
			// If not includes both, do not append current item to the list result.
			itemValueForCompare := strings.ToLower(kv.Value)
			if !(strings.Contains(itemValueForCompare, strings.ToLower(filterKey)) &&
				strings.Contains(itemValueForCompare, strings.ToLower(filterVal))) {
				continue
			}
		}

		tbK8sCInfo, err := GetK8sCluster(nsId, storedTbK8sCInfo.Id)
		if err != nil {
			// Not in Spider: mark rather than remove, as the CSP cluster may survive
			unregistered := isSpiderK8sClusterUnregistered(err)
			if unregistered {
				log.Warn().Msgf("K8sCluster(%s) is not registered in CB-Spider; marking stored info", storedTbK8sCInfo.Id)
				storedTbK8sCInfo.Status = model.K8sClusterInactive
				storedTbK8sCInfo.SystemMessage = k8sClusterNotInSpiderMessage
				storeK8sClusterInfo(nsId, &storedTbK8sCInfo)
			}
			// If circuit breaker is active or too many requests error, use stored info with warning
			if unregistered || strings.Contains(err.Error(), "API call temporarily blocked") || strings.Contains(err.Error(), "circuit breaker") || strings.Contains(err.Error(), "too many same requests") {
				log.Warn().Err(err).Msgf("Using stored cluster info for K8sCluster(%s)", storedTbK8sCInfo.Id)
				// Add label info (labels already include user labels merged at creation time)
				if labelInfo, labelErr := label.GetLabels(model.StrK8s, storedTbK8sCInfo.Uid); labelErr == nil {
					storedTbK8sCInfo.Label = labelInfo.Labels
				}
				// Let callers tell stored info apart from a live CB-Spider result
				if storedTbK8sCInfo.SystemMessage == "" {
					storedTbK8sCInfo.SystemMessage = staleK8sClusterInfoMessage
				}
				tbK8sCInfoList = append(tbK8sCInfoList, storedTbK8sCInfo)
			} else {
				log.Err(err).Msgf("Failed to get K8sCluster(%s) in list", storedTbK8sCInfo.Id)
			}
			continue
		}

		tbK8sCInfoList = append(tbK8sCInfoList, *tbK8sCInfo)
	}

	return tbK8sCInfoList, nil
}

// DeleteK8sCluster deletes a k8s cluster
func DeleteK8sCluster(nsId, k8sClusterId, option string) (bool, error) {
	log.Info().Msg("DeleteK8sCluster")

	check, err := CheckK8sCluster(nsId, k8sClusterId)

	if err != nil {
		log.Err(err).Msgf("Failed to Delete K8sCluster(%s)", k8sClusterId)
		return false, err
	}

	if !check {
		err := fmt.Errorf("not exist")
		log.Err(err).Msgf("Failed to Delete K8sCluster(%s)", k8sClusterId)
		return false, err
	}

	// Get model.K8sClusterInfo object from kvstore
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Delete K8sCluster(%s)", k8sClusterId)
		return false, err
	}

	// Create Req body
	type JsonTemplate struct {
		ConnectionName string
	}
	requestBody := JsonTemplate{
		ConnectionName: tbK8sCInfo.ConnectionName,
	}

	client := clientManager.NewHttpClient()
	url := model.SpiderRestUrl + "/cluster/" + tbK8sCInfo.CspResourceName
	if option == "force" {
		url += "?force=true"
	}
	method := "DELETE"
	client.SetTimeout(20 * time.Minute)

	var spRes model.SpiderBooleanInfo
	_, spErr := clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spRes,
		clientManager.VeryShortDuration,
	)
	deleted := spErr == nil && strings.EqualFold(spRes.Result, "true")

	log.Debug().Msgf("option=%s", option)
	if option == "force" {
		if !deleted {
			log.Warn().Err(spErr).Msgf("Force deletion of K8sCluster(%s): CB-Spider did not confirm deletion (Result=%q); removing the record anyway (the CSP cluster may remain as an orphan)", k8sClusterId, spRes.Result)
		}
	} else if !deleted {
		// Spider answers Result=false, or an error, when it found nothing to delete:
		// it drops its own record once the CSP reports not-found. A retry can never
		// succeed then, so confirm with a GET and purge the stale record.
		if isSpiderK8sClusterUnregistered(spErr) || isSpiderK8sClusterUnregistered(getSpiderK8sCluster(tbK8sCInfo.ConnectionName, tbK8sCInfo.CspResourceName)) {
			log.Warn().Msgf("K8sCluster(%s) no longer exists in CB-Spider; removing stale stored info", k8sClusterId)
		} else {
			err = spErr
			if err == nil {
				err = fmt.Errorf("CB-Spider did not delete K8sCluster(%s) (Result=%q) and it still exists", k8sClusterId, spRes.Result)
			}
			log.Err(err).Msgf("Failed to Delete K8sCluster(%s)", k8sClusterId)
			return false, err
		}
	}

	err = deleteK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Delete K8sCluster(%s)", k8sClusterId)
		return false, err
	}

	return true, nil
}

const (
	// staleK8sClusterInfoMessage marks a K8sClusterInfo served from the kvstore because
	// CB-Spider could not be queried, so it may not reflect the cluster's current state.
	staleK8sClusterInfoMessage = "Stored info returned because CB-Spider could not be queried; the status may be stale"

	// k8sClusterNotInSpiderMessage is persisted on a K8sClusterInfo that CB-Spider
	// reported as not registered.
	k8sClusterNotInSpiderMessage = "Not registered in CB-Spider; the cluster may have been deleted outside CB-Tumblebug. Delete this K8sCluster to remove the record"
)

// isSpiderK8sClusterUnregistered reports whether a CB-Spider error says the cluster is
// not registered in the connection. Spider drops its record only after the CSP
// reports the cluster gone, or on a forced delete.
func isSpiderK8sClusterUnregistered(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "does not exist in connection")
}

// getSpiderK8sCluster queries CB-Spider for the cluster, bypassing the response
// cache, and returns the call's error.
func getSpiderK8sCluster(connectionName, cspResourceName string) error {
	type JsonTemplate struct {
		ConnectionName string
	}
	requestBody := JsonTemplate{
		ConnectionName: connectionName,
	}

	var spClusterRes model.SpiderClusterRes
	_, err := clientManager.ExecuteHttpRequest(
		clientManager.NewHttpClient(),
		"GET",
		model.SpiderRestUrl+"/cluster/"+cspResourceName,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spClusterRes,
		0,
	)
	return err
}

// DeleteAllK8sCluster deletes all clusters
func DeleteAllK8sCluster(nsId, subString, option string) (*model.IdList, error) {
	log.Info().Msg("DeleteAllK8sCluster")

	deletedK8sClusters := &model.IdList{}

	err := common.CheckString(nsId)
	if err != nil {
		log.Err(err).Msgf("Failed to Delete All K8sCluster")
		return deletedK8sClusters, err
	}

	k8sClusterIdList, err := ListK8sClusterId(nsId)
	if err != nil {
		return deletedK8sClusters, err
	}

	for _, v := range k8sClusterIdList {
		// if subString is provided, check the k8sClusterId contains the subString.
		if subString == "" || strings.Contains(v, subString) {
			deleteStatus := ""

			res, err := DeleteK8sCluster(nsId, v, option)

			if err != nil {
				deleteStatus = err.Error()
			} else {
				deleteStatus = " [" + fmt.Sprintf("%t", res) + "]"
			}

			deletedK8sClusters.IdList = append(deletedK8sClusters.IdList, "Cluster: "+v+deleteStatus)
		}
	}
	return deletedK8sClusters, nil
}

// UpgradeK8sCluster upgrades an existing k8s cluster to the specified version
func UpgradeK8sCluster(ctx context.Context, nsId string, k8sClusterId string, u *model.UpgradeK8sClusterReq, skipVersionCheck bool) (*model.K8sClusterInfo, error) {
	log.Info().Msg("UpgradeK8sCluster")

	emptyObj := &model.K8sClusterInfo{}

	err := validate.Struct(u)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
			return emptyObj, err
		}

		return emptyObj, err
	}

	check, err := CheckK8sCluster(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	if !check {
		err := fmt.Errorf("not exist")
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Get model.K8sClusterInfo from kvstore
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Check for K8sCluster Enablement from K8sClusterSetting
	err = checkK8sClusterEnablement(tbK8sCInfo.ConnectionName)
	if err != nil {
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Validate
	err = validateAtUpgradeK8sCluster(tbK8sCInfo.ConnectionName, u, skipVersionCheck)
	if err != nil {
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Build RequestBody for model.SpiderUpgradeClusterReq{}
	spVersion := u.Version
	requestBody := model.SpiderUpgradeClusterReq{
		ConnectionName: tbK8sCInfo.ConnectionName,
		ReqInfo: model.SpiderUpgradeClusterReqInfo{
			Version: spVersion,
		},
	}

	client := clientManager.NewHttpClient()
	url := model.SpiderRestUrl + "/cluster/" + tbK8sCInfo.CspResourceName + "/upgrade"
	method := "PUT"
	client.SetTimeout(10 * time.Minute)

	var spClusterRes model.SpiderClusterRes
	_, err = clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(requestBody),
		&requestBody,
		&spClusterRes,
		clientManager.MediumDuration,
	)

	if err != nil {
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Update/Get model.K8sClusterInfo object to/from kvstore
	updateK8sClusterInfoFromSpiderClusterInfo(tbK8sCInfo, &spClusterRes.SpiderClusterInfo)
	tbK8sCInfo.SpiderViewK8sClusterDetail = spClusterRes.SpiderClusterInfo
	storeK8sClusterInfo(nsId, tbK8sCInfo)

	storedTbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	// Update label info using CreateOrUpdateLabel
	labels := map[string]string{
		model.LabelVersion:     tbK8sCInfo.Version,
		model.LabelCreatedTime: tbK8sCInfo.CreatedTime.String(),
	}
	k8sClusterKey := common.GenK8sClusterKey(nsId, k8sClusterId)
	err = label.CreateOrUpdateLabel(ctx, model.StrK8s, storedTbK8sCInfo.Uid, k8sClusterKey, labels)
	if err != nil {
		log.Err(err).Msgf("Failed to Upgrade a K8sCluster(%s)", k8sClusterId)
		return emptyObj, err
	}

	return storedTbK8sCInfo, nil
}

// checkK8sClusterEnablement returns the enablement status(nil or error) for K8sCluster related to Connection.
func checkK8sClusterEnablement(connectionName string) error {
	connConfig, err := common.GetConnConfig(connectionName)
	if err != nil {
		err := fmt.Errorf("failed to get the connConfig %s: %s", connectionName, err.Error())
		return err
	}

	cloudType := connConfig.ProviderName

	// Convert cloud type to field name (e.g., AWS to Aws, OPENSTACK to Openstack)
	lowercase := strings.ToLower(cloudType)
	fnCloudType := strings.ToUpper(string(lowercase[0])) + lowercase[1:]

	// Get cloud setting with field name
	cloudSetting := model.CloudSetting{}

	getCloudSetting := func() {
		cloudField := reflect.ValueOf(&common.RuntimeConf.Cloud).Elem().FieldByName(fnCloudType)
		if cloudField.IsValid() {
			cloudSetting = cloudField.Interface().(model.CloudSetting)
		} else {
			// Fallback to Common setting if CSP-specific setting is not defined
			cloudSetting = common.RuntimeConf.Cloud.Common
		}
	}

	getCloudSetting()

	if cloudSetting.K8sCluster.Enable != "y" {
		err := fmt.Errorf("k8scluster management function is not enabled for cloud(%s)", fnCloudType)
		return err
	}

	return nil
}

func validateAtCreateK8sCluster(tbK8sClusterReq *model.K8sClusterReq, skipVersionCheck bool) error {
	connConfig, err := common.GetConnConfig(tbK8sClusterReq.ConnectionName)
	if err != nil {
		log.Err(err).Msgf("Failed to get connection config")
		return err
	}

	// Validate K8sCluster Version (skip if skipVersionCheck is true)
	if !skipVersionCheck {
		err = validateK8sVersion(connConfig.ProviderName, connConfig.RegionDetail.RegionName, tbK8sClusterReq.Version)
		if err != nil {
			log.Err(err).Msgf("Requested K8sVersion(%s)", tbK8sClusterReq.Version)
			return err
		}
	} else {
		log.Warn().Msgf("K8sCluster version validation skipped for version: %s", tbK8sClusterReq.Version)
	}

	// Get K8sNodeGroups On K8s Creation setting
	k8sNgOnCreation, err := common.GetK8sNodeGroupsOnK8sCreation(connConfig.ProviderName)
	if err != nil {
		log.Err(err).Msgf("Failed to Get Nodegroups on K8sCluster Creation")
		return err
	}

	// Validate K8sNodeGroups On K8s Creation only if required by the CSP
	if k8sNgOnCreation {
		// CSP requires nodegroups at creation time (e.g., Azure, GCP, NHN, NCP)
		if len(tbK8sClusterReq.K8sNodeGroupList) <= 0 {
			err := fmt.Errorf("NodeGroups are required at K8sCluster creation for provider '%s'", connConfig.ProviderName)
			log.Err(err).Msg("Need to Set One or more K8sNodeGroupList")
			return err
		}

		// Validate K8sNodeGroup's Naming Rule (only when nodegroups are required)
		for _, ng := range tbK8sClusterReq.K8sNodeGroupList {
			if err := common.ValidateK8sNodeGroupName(connConfig.ProviderName, ng.Name); err != nil {
				log.Err(err).Msg("Invalid NodeGroup name")
				return err
			}
		}

		// Validate ImageId only if nodeImageDesignation is true
		nodeImageDesignation, err := common.GetK8sNodeImageDesignation(connConfig.ProviderName)
		if err != nil {
			log.Err(err).Msgf("Failed to Get Node Image Designation setting")
			return err
		}

		if !nodeImageDesignation {
			// CSP does not support image designation (e.g., Azure, NCP)
			// Check if user specified imageId when it's not allowed
			for _, ng := range tbK8sClusterReq.K8sNodeGroupList {
				if ng.ImageId != "" && ng.ImageId != "default" {
					log.Warn().Msgf("Provider(%s) does not support image designation. ImageId(%s) will be ignored.",
						connConfig.ProviderName, ng.ImageId)
					// Don't return error, just warn and continue (Spider will handle it)
				}
			}
		}
	} else {
		// CSP does not require nodegroups at creation time (e.g., AWS, Alibaba, Tencent)
		if len(tbK8sClusterReq.K8sNodeGroupList) > 0 {
			err := fmt.Errorf("NodeGroups should not be specified at K8sCluster creation for provider '%s'. Use AddK8sNodeGroup API after cluster creation.",
				connConfig.ProviderName)
			log.Err(err).Msg("K8sNodeGroupList should be empty")
			return err
		}
	}

	return nil
}

func validateAtUpgradeK8sCluster(connectionName string, tbUpgradeK8sClusterReq *model.UpgradeK8sClusterReq, skipVersionCheck bool) error {
	connConfig, err := common.GetConnConfig(connectionName)
	if err != nil {
		log.Err(err).Msgf("Failed to get connection config")
		return err
	}

	// Validate K8sCluster Version (skip if skipVersionCheck is true)
	if !skipVersionCheck {
		err = validateK8sVersion(connConfig.ProviderName, connConfig.RegionDetail.RegionName, tbUpgradeK8sClusterReq.Version)
		if err != nil {
			log.Err(err).Msgf("Requested K8sVersion(%s)", tbUpgradeK8sClusterReq.Version)
			return err
		}
	} else {
		log.Warn().Msgf("K8sCluster version validation skipped for upgrade version: %s", tbUpgradeK8sClusterReq.Version)
	}

	return nil
}

// validateK8sRootDiskType rejects an empty root disk type for a provider whose node groups need
// one (k8sclusterinfo.yaml lists a specific disk type, e.g., Alibaba cloud_essd). The CSP rejects
// such a request anyway; this gives a clear error before calling CB-Spider. The dynamic
// K8sCluster APIs fill the type from k8sclusterinfo.yaml.
func validateK8sRootDiskType(providerName, regionName, diskType string) error {
	if diskType != "" && !strings.EqualFold(diskType, "default") {
		return nil
	}
	rootDisk, ok := common.GetK8sRootDisk(providerName, regionName)
	if !ok || len(rootDisk.Type) == 0 || rootDisk.Type[0].Id == "" || strings.EqualFold(rootDisk.Type[0].Id, "default") {
		return nil
	}
	return fmt.Errorf("provider(%s) requires a root disk type for K8s node groups: set rootDiskType (e.g., %q) and rootDiskSize (e.g., %d)",
		providerName, rootDisk.Type[0].Id, rootDisk.Size.Min)
}

func validateK8sVersion(providerName, regionName, version string) error {
	availableVersion, err := common.GetAvailableK8sVersion(providerName, regionName)
	if err != nil {
		return err
	}

	valid := false
	versionIdList := []string{}
	for _, verDetail := range *availableVersion {
		if strings.EqualFold(verDetail.Id, version) {
			valid = true
			break
		} else {
			versionIdList = append(versionIdList, verDetail.Id)
		}
	}

	if valid == false {
		return fmt.Errorf("Available K8sCluster Version(k8sclusterinfo.yaml) for Provider/Region(%s/%s): %s",
			providerName, regionName, strings.Join(versionIdList, ", "))
	}

	return nil
}

func updateK8sClusterNetworkInfoFromSpiderNetworkInfo(tbK8sCNInfo *model.K8sClusterNetworkInfo, spNetworkInfo *model.SpiderNetworkInfo) {
	tbKeyValueList := convertSpiderKeyValueListToTbKeyValueList(spNetworkInfo.KeyValueList)

	tbK8sCNInfo.KeyValueList = tbKeyValueList
}

func updateK8sNodeGroupInfoFromSpiderNodeGroupInfo(tbK8sNGInfo *model.K8sNodeGroupInfo, spNGInfo *model.SpiderNodeGroupInfo) {
	// Update basic identification info from Spider response
	tbK8sNGInfo.Id = spNGInfo.IId.NameId
	tbK8sNGInfo.Name = spNGInfo.IId.NameId

	// Keep existing ImageId and SpecId if they are set, otherwise try to get from Spider
	if tbK8sNGInfo.ImageId == "" {
		tbK8sNGInfo.ImageId = spNGInfo.ImageIID.SystemId
	}
	if tbK8sNGInfo.SpecId == "" {
		tbK8sNGInfo.SpecId = spNGInfo.VMSpecName
	}
	if tbK8sNGInfo.SshKeyId == "" {
		tbK8sNGInfo.SshKeyId = spNGInfo.KeyPairIID.NameId
	}

	tbK8sNGInfo.RootDiskType = spNGInfo.RootDiskType
	tbK8sNGInfo.RootDiskSize, _ = strconv.Atoi(spNGInfo.RootDiskSize)
	tbK8sNGInfo.OnAutoScaling = spNGInfo.OnAutoScaling
	tbK8sNGInfo.DesiredNodeSize = spNGInfo.DesiredNodeSize
	tbK8sNGInfo.MinNodeSize = spNGInfo.MinNodeSize
	tbK8sNGInfo.MaxNodeSize = spNGInfo.MaxNodeSize
	tbK8sNGInfo.Status = convertSpiderNodeGroupStatusToK8sNodeGroupStatus(spNGInfo.Status)

	tbK8sNGInfo.K8sNodes = []model.K8sNodeInfo{}
	for _, v := range spNGInfo.Nodes {
		tbK8sNGInfo.K8sNodes = append(tbK8sNGInfo.K8sNodes, model.K8sNodeInfo{
			CspResourceName: v.NameId,
			CspResourceId:   v.SystemId,
		})
	}

	tbK8sNGInfo.KeyValueList = convertSpiderKeyValueListToTbKeyValueList(spNGInfo.KeyValueList)

	tbK8sNGInfo.CspResourceName = spNGInfo.IId.NameId
	tbK8sNGInfo.CspResourceId = spNGInfo.IId.SystemId

	tbK8sNGInfo.SpiderViewK8sNodeGroupDetail = *spNGInfo
}

func updateK8sAccessInfoFromSpiderAccessInfo(tbK8sAccInfo *model.K8sAccessInfo, spAccInfo *model.SpiderAccessInfo) {
	tbK8sAccInfo.Endpoint = spAccInfo.Endpoint
	tbK8sAccInfo.Kubeconfig = spAccInfo.Kubeconfig
}

func updateK8sAddonsInfoFromSpiderAddonsInfo(tbK8sAddInfo *model.K8sAddonsInfo, spAddInfo *model.SpiderAddonsInfo) {
	tbK8sAddInfo.KeyValueList = convertSpiderKeyValueListToTbKeyValueList(spAddInfo.KeyValueList)
}

// removeNodeGroupFromLocalClusterInfo removes a node group from local cluster info after successful CSP deletion
func removeNodeGroupFromLocalClusterInfo(nsId, k8sClusterId, k8sNodeGroupName string) error {
	// Get current cluster info
	tbK8sCInfo, err := getK8sClusterInfo(nsId, k8sClusterId)
	if err != nil {
		return fmt.Errorf("failed to get cluster info: %w", err)
	}

	// Find and remove the node group
	var updatedNodeGroups []model.K8sNodeGroupInfo
	found := false
	for _, ng := range tbK8sCInfo.K8sNodeGroupList {
		if ng.Name != k8sNodeGroupName {
			updatedNodeGroups = append(updatedNodeGroups, ng)
		} else {
			found = true
		}
	}

	if !found {
		log.Debug().Msgf("NodeGroup %s not found in local cluster info, might be already removed", k8sNodeGroupName)
		return nil
	}

	// Update the cluster info with the new node group list
	tbK8sCInfo.K8sNodeGroupList = updatedNodeGroups

	// Store the updated cluster info
	storeK8sClusterInfo(nsId, tbK8sCInfo)

	log.Info().Msgf("Successfully removed NodeGroup %s from local cluster info", k8sNodeGroupName)
	return nil
}

func convertSpiderKeyValueListToTbKeyValueList(spKeyValueList []model.KeyValue) []model.KeyValue {
	var tbKeyValueList []model.KeyValue
	for _, v := range spKeyValueList {
		tbKeyValueList = append(tbKeyValueList, v)
	}
	return tbKeyValueList
}

func updateK8sClusterInfoFromSpiderClusterInfo(tbK8sCInfo *model.K8sClusterInfo, spCInfo *model.SpiderClusterInfo) {
	// CB-Spider answered for the cluster, so it is registered again
	if tbK8sCInfo.SystemMessage == k8sClusterNotInSpiderMessage {
		tbK8sCInfo.SystemMessage = ""
	}
	tbK8sCInfo.Version = spCInfo.Version
	updateK8sClusterNetworkInfoFromSpiderNetworkInfo(&tbK8sCInfo.Network, &spCInfo.Network)
	updateK8sNodeGroupInfoListFromSpiderNodeGroupInfoList(&tbK8sCInfo.K8sNodeGroupList, &spCInfo.NodeGroupList)
	updateK8sAccessInfoFromSpiderAccessInfo(&tbK8sCInfo.AccessInfo, &spCInfo.AccessInfo)
	updateK8sAddonsInfoFromSpiderAddonsInfo(&tbK8sCInfo.Addons, &spCInfo.Addons)
	tbK8sCInfo.Status = convertSpiderClusterStatusToK8sClusterStatus(spCInfo.Status)
	tbK8sCInfo.CreatedTime = spCInfo.CreatedTime
	tbK8sCInfo.KeyValueList = convertSpiderKeyValueListToTbKeyValueList(spCInfo.KeyValueList)

	tbK8sCInfo.CspResourceName = spCInfo.IId.NameId
	tbK8sCInfo.CspResourceId = spCInfo.IId.SystemId
}

// normalizeK8sNodeGroupOnAutoScaling canonicalizes K8sNodeGroupReq.OnAutoScaling in place so
// that every downstream consumer - the TB metadata and the value forwarded to CB-Spider -
// agrees on a single "true"/"false" string.
//
// An empty value takes the documented default of "true". A value that is not a boolean is
// rejected rather than silently coerced: previously TB recorded such a value as true while
// forwarding the raw string to CB-Spider, so the recorded state and the actual cluster could
// diverge.
//
// This runs on the shared creation path, so it applies to both the dynamic and non-dynamic
// endpoints.
func normalizeK8sNodeGroupOnAutoScaling(tbK8sNGReq *model.K8sNodeGroupReq) error {
	if tbK8sNGReq.OnAutoScaling == "" {
		tbK8sNGReq.OnAutoScaling = "true"
		return nil
	}

	on, err := strconv.ParseBool(tbK8sNGReq.OnAutoScaling)
	if err != nil {
		return fmt.Errorf("invalid onAutoScaling value %q for K8sNodeGroup(%s): must be a boolean such as \"true\" or \"false\"",
			tbK8sNGReq.OnAutoScaling, tbK8sNGReq.Name)
	}

	tbK8sNGReq.OnAutoScaling = strconv.FormatBool(on)
	return nil
}

func fillK8sNodeGroupInfoFromK8sNodeGroupReq(tbK8sNGInfo *model.K8sNodeGroupInfo, tbK8sNGReq *model.K8sNodeGroupReq) {
	tbK8sNGInfo.Id = tbK8sNGReq.Name
	tbK8sNGInfo.Name = tbK8sNGReq.Name
	tbK8sNGInfo.ImageId = tbK8sNGReq.ImageId
	tbK8sNGInfo.SpecId = tbK8sNGReq.SpecId
	tbK8sNGInfo.RootDiskType = tbK8sNGReq.RootDiskType
	tbK8sNGInfo.RootDiskSize = tbK8sNGReq.RootDiskSize
	tbK8sNGInfo.SshKeyId = tbK8sNGReq.SshKeyId

	// OnAutoScaling is normalized to "true"/"false" by normalizeK8sNodeGroupOnAutoScaling
	// before this point, so parsing cannot fail here.
	tbK8sNGInfo.OnAutoScaling, _ = strconv.ParseBool(tbK8sNGReq.OnAutoScaling)

	tbK8sNGInfo.DesiredNodeSize = tbK8sNGReq.DesiredNodeSize
	tbK8sNGInfo.MinNodeSize = tbK8sNGReq.MinNodeSize
	tbK8sNGInfo.MaxNodeSize = tbK8sNGReq.MaxNodeSize
}

func fillK8sNodeGroupInfoListFromK8sNodeGroupReqList(tbK8sNGInfoList *[]model.K8sNodeGroupInfo, tbK8sNGReqList *[]model.K8sNodeGroupReq) {
	var err error
	if tbK8sNGInfoList == nil {
		err = fmt.Errorf("invalid K8sNodeGroupInfoList")
		log.Err(err).Msg("")
		return
	}
	if tbK8sNGReqList == nil {
		err = fmt.Errorf("invalid K8sNodeGroupReqList")
		log.Err(err).Msg("")
		return
	}

	for _, tbK8sNGReq := range *tbK8sNGReqList {
		tbK8sNGInfo := model.K8sNodeGroupInfo{}
		fillK8sNodeGroupInfoFromK8sNodeGroupReq(&tbK8sNGInfo, &tbK8sNGReq)
		*tbK8sNGInfoList = append(*tbK8sNGInfoList, tbK8sNGInfo)
	}
}

func updateK8sNodeGroupInfoListFromSpiderNodeGroupInfoList(tbK8sNGInfoList *[]model.K8sNodeGroupInfo, spNGInfoList *[]model.SpiderNodeGroupInfo) {
	var err error
	if tbK8sNGInfoList == nil {
		err = fmt.Errorf("invalid K8sNodeGroupInfoList")
		log.Err(err).Msg("")
		return
	}
	if spNGInfoList == nil {
		err = fmt.Errorf("invalid SpiderNodeGroupInfoList")
		log.Err(err).Msg("")
		return
	}

	// Make tbK8sNGInfoListNew without deleted NodeGroupInfo from tbK8sNGInfoList
	var newList []model.K8sNodeGroupInfo
	for _, tbK8sNGInfo := range *tbK8sNGInfoList {
		found := false
		for _, spNGInfo := range *spNGInfoList {
			if tbK8sNGInfo.Name == spNGInfo.IId.NameId {
				found = true
				break
			}
		}
		if found == true {
			newList = append(newList, tbK8sNGInfo)
		}
	}

	// Update recent SpiderNodeGroupInfo to K8sNodeGroupInfo
	var absentList []model.K8sNodeGroupInfo
	for _, spNGInfo := range *spNGInfoList {
		found := false
		for i := range newList {
			if newList[i].Name == spNGInfo.IId.NameId {
				updateK8sNodeGroupInfoFromSpiderNodeGroupInfo(&newList[i], &spNGInfo)
				found = true
				break
			}
		}
		if found == false {
			// Rebuild from what TB already knew, so TB-only fields (notably
			// IsInitialNodeGroup, which guards deletion) survive a transient snapshot
			absentInfo := model.K8sNodeGroupInfo{}
			for _, known := range *tbK8sNGInfoList {
				if known.Name == spNGInfo.IId.NameId {
					absentInfo = known
					break
				}
			}
			updateK8sNodeGroupInfoFromSpiderNodeGroupInfo(&absentInfo, &spNGInfo)
			absentList = append(absentList, absentInfo)
		}
	}

	if len(absentList) > 0 {
		newList = append(newList, absentList...)
	}

	// Replace *tbK8sNGInfoList to newList
	*tbK8sNGInfoList = newList
}

func convertSpiderClusterStatusToK8sClusterStatus(spClusterStatus model.SpiderClusterStatus) model.K8sClusterStatus {
	if spClusterStatus == model.SpiderClusterCreating {
		return model.K8sClusterCreating
	} else if spClusterStatus == model.SpiderClusterActive {
		return model.K8sClusterActive
	} else if spClusterStatus == model.SpiderClusterInactive {
		return model.K8sClusterInactive
	} else if spClusterStatus == model.SpiderClusterUpdating {
		return model.K8sClusterUpdating
	} else if spClusterStatus == model.SpiderClusterDeleting {
		return model.K8sClusterDeleting
	}

	return model.K8sClusterInactive
}

func convertSpiderNodeGroupStatusToK8sNodeGroupStatus(spNodeGroupStatus model.SpiderNodeGroupStatus) model.K8sNodeGroupStatus {
	if spNodeGroupStatus == model.SpiderNodeGroupCreating {
		return model.K8sNodeGroupCreating
	} else if spNodeGroupStatus == model.SpiderNodeGroupActive {
		return model.K8sNodeGroupActive
	} else if spNodeGroupStatus == model.SpiderNodeGroupInactive {
		return model.K8sNodeGroupInactive
	} else if spNodeGroupStatus == model.SpiderNodeGroupUpdating {
		return model.K8sNodeGroupUpdating
	} else if spNodeGroupStatus == model.SpiderNodeGroupDeleting {
		return model.K8sNodeGroupDeleting
	}

	return model.K8sNodeGroupInactive
}

// acceptsRawK8sNodeImage returns true for type-identifier CSPs whose node pool API also
// takes a raw image ID and checks it itself. TKE (NodePoolOs) refuses an OS that the
// cluster version does not support.
func acceptsRawK8sNodeImage(providerName string) bool {
	switch csp.ResolveCloudPlatform(providerName) {
	case csp.Tencent:
		return true
	}
	return false
}

// validateK8sImageForProvider validates that the provided imageId is a registered
// K8s node image type for CSPs that use the type-identifier model (AWS/GCP/Alibaba/Tencent).
// Only image entries registered via cloudimage.csv (IsKubernetesImage=true) are
// accepted, except that Tencent also accepts a raw image ID (see acceptsRawK8sNodeImage).
func validateK8sImageForProvider(nsId, providerName, imageId string) error {
	if !usesTypeIdentifierK8sImage(providerName) {
		return nil
	}
	imgInfo, err := GetImage(nsId, imageId)
	if err != nil {
		imgInfo, err = GetImage(model.SystemCommonNs, imageId)
		if err != nil {
			return fmt.Errorf("image(%s) not found", imageId)
		}
	}
	if !imgInfo.IsKubernetesImage && !acceptsRawK8sNodeImage(providerName) {
		return fmt.Errorf(
			"provider(%s) requires a registered K8s node image type for cluster creation. "+
				"Image(%s) is not a valid K8s node image type. "+
				"Use searchImage(isKubernetesImage=true, provider=%s) to find valid options",
			providerName, imageId, providerName,
		)
	}
	return nil
}
