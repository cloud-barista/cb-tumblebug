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
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/common/apierr"
	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/common/label"
	"github.com/cloud-barista/cb-tumblebug/src/core/common/netutil"
	ktcsp "github.com/cloud-barista/cb-tumblebug/src/core/csp/kt"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	csptypes "github.com/cloud-barista/cb-tumblebug/src/core/model/csp"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
	validator "github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

// EffectiveVNetCidrBlock returns a parseable parent CIDR block for a VNet.
// For CSPs like GCP whose VPCs carry no VPC-level CIDR (or where CB-Spider
// populates a placeholder string like "GCP VPC does not support IPv4_CIDR"),
// it derives the enclosing /16 supernet from the first existing subnet CIDR.
func EffectiveVNetCidrBlock(vNetInfo model.VNetInfo) string {
	if _, _, err := net.ParseCIDR(vNetInfo.CidrBlock); err == nil {
		return vNetInfo.CidrBlock
	}
	for _, s := range vNetInfo.SubnetInfoList {
		if ip, ipNet, err := net.ParseCIDR(s.IPv4_CIDR); err == nil {
			ones, bits := ipNet.Mask.Size()
			if bits == 32 && ones > 16 {
				mask16 := net.CIDRMask(16, 32)
				return ip.Mask(mask16).String() + "/16"
			}
		}
	}
	return vNetInfo.CidrBlock
}

// SubnetReqStructLevelValidation is a function to validate 'SubnetReq' object.
func SubnetReqStructLevelValidation(sl validator.StructLevel) {

	u := sl.Current().Interface().(model.SubnetReq)

	err := common.CheckString(u.Name)
	if err != nil {
		// ReportError(field any, fieldName, structFieldName, tag, param string)
		sl.ReportError(u.Name, "name", "Name", err.Error(), "")
	}
}

func ValidateSubnetReq(subnetReq *model.SubnetReq, existingVNet model.VNetInfo) error {
	log.Debug().Msg("ValidateSubnetReq")
	log.Trace().Msgf("Subnet: %+v", subnetReq)

	err := validate.Struct(subnetReq)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			return err
		}
		return err
	}

	// Validate zone in each subnet. Resolve the region detail from the connection's config
	// (its actual provider/region), not by splitting the connection name.
	connConfig, err := common.GetConnConfig(existingVNet.ConnectionName)
	if err != nil {
		log.Error().Err(err).Msg("")
		return err
	}
	regionDetail := connConfig.RegionDetail
	if regionDetail.RegionName == "" && len(regionDetail.Zones) == 0 {
		err := fmt.Errorf("invalid region/zone for connection: %s", existingVNet.ConnectionName)
		log.Error().Err(err).Msg("")
		return err
	}

	// Validate the zone
	zones := regionDetail.Zones
	if subnetReq.Zone != "" {
		if !ContainsZone(zones, subnetReq.Zone) {
			err := fmt.Errorf("invalid zone: %s", subnetReq.Zone)
			log.Error().Err(err).Msg("")
			return err
		}
	}

	// A network object for validation
	var network netutil.Network
	var subnets []netutil.Network

	network = netutil.Network{
		CidrBlock: EffectiveVNetCidrBlock(existingVNet),
	}
	for _, subnetInfo := range existingVNet.SubnetInfoList {
		subnet := netutil.Network{
			CidrBlock: subnetInfo.IPv4_CIDR,
		}
		subnets = append(subnets, subnet)
	}
	subnet := netutil.Network{
		CidrBlock: subnetReq.IPv4_CIDR,
	}
	subnets = append(subnets, subnet)

	network.Subnets = subnets
	log.Trace().Msgf("network: %+v", network)

	// Validate the network object
	err = netutil.ValidateNetwork(network)
	if err != nil {
		log.Error().Err(err).Msg("")
		return err
	}

	return nil
}

// The spiderXxx structs are used to call the Spider REST API
// Ref:
// 2024-08-22 https://github.com/cloud-barista/cb-spider/blob/master/api-runtime/rest-runtime/VPC-SubnetRest.go
// 2024-08-22 https://github.com/cloud-barista/cb-spider/blob/master/cloud-control-manager/cloud-driver/interfaces/resources/VPCHandler.go

// Synchronized the request body with the Spider API

type spiderAddSubnetRequest struct {
	ConnectionName  string                     `json:"ConnectionName" validate:"required" example:"aws-connection"`
	IDTransformMode string                     `json:"IDTransformMode,omitempty" validate:"omitempty" example:"ON"` // ON: transform CSP ID, OFF: no-transform CSP ID
	ReqInfo         spiderAddSubnetRequestInfo `json:"ReqInfo" validate:"required"`
}

type spiderAddSubnetRequestInfo struct {
	Name      string           `json:"Name" validate:"required" example:"subnet-01"`
	Zone      string           `json:"Zone,omitempty" validate:"omitempty" example:"us-east-1b"` // target zone for the subnet, if not specified, it will be created in the same zone as the Connection.
	IPv4_CIDR string           `json:"IPv4_CIDR" validate:"required" example:"10.0.12.0/22"`
	TagList   []model.KeyValue `json:"TagList,omitempty" validate:"omitempty"`
}

// SubnetRegisterRequest represents the request body for registering a subnet.
type spiderSubnetRegisterRequest struct {
	ConnectionName string                          `json:"ConnectionName" validate:"required" example:"aws-connection"`
	ReqInfo        spiderSubnetRegisterRequestInfo `json:"ReqInfo" validate:"required"`
}

type spiderSubnetRegisterRequestInfo struct {
	Name    string `json:"Name" validate:"required" example:"subnet-01"`
	Zone    string `json:"Zone,omitempty" validate:"omitempty" example:"us-east-1a"`
	VPCName string `json:"VPCName" validate:"required" example:"vpc-01"`
	CSPId   string `json:"CSPId" validate:"required" example:"csp-subnet-1234"`
}

type spiderSubnetUnregisterRequest struct {
	ConnectionName string `json:"ConnectionName" validate:"required" example:"aws-connection"`
	ReqInfo        struct {
		VPCName string `json:"VPCName" validate:"required" example:"vpc-01"`
	} `json:"ReqInfo" validate:"required"`
}

type spiderSubnetRemoveReq struct {
	ConnectionName string // Connection name for the cloud provider
}

// type spiderCspSubnetRemoveReq struct {
// 	ConnectionName string // Connection name for the cloud provider
// }

// The spiderSubnetInfo struct is a union of the properties in
// Spider's 'subnetRegisterReq', 'req' in AddSubnet(), and 'SubnetInfo' structs.
type spiderSubnetInfo struct {
	IId          model.IID        // {NameId, SystemId}
	Zone         string           // Zone of the Subnet
	IPv4_CIDR    string           // CIDR block of the Subnet
	TagList      []model.KeyValue // List of key-value tags for the Subnet
	KeyValueList []model.KeyValue // List of key-value pairs indicating CSP-side response
	// Name         string           // Name of the Subnet
}

// CreateSubnet creates and returns the vNet object
func CreateSubnet(ctx context.Context, nsId string, vNetId string, subnetReq *model.SubnetReq) (model.SubnetInfo, error) {
	log.Info().Msg("CreateSubnet")

	log.Trace().Msgf("subnetReq: %+v", subnetReq)

	// subnet objects
	var emptyRet model.SubnetInfo
	var vNetInfo model.VNetInfo
	var subnetInfo model.SubnetInfo
	var err error = nil

	/*
	 *	Validate the input parameters
	 */

	// Validate the input parameters
	err = common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = validate.Struct(subnetReq)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			log.Error().Err(err).Msg("")
			return emptyRet, err
		}

		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(subnetReq.Name)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	subnetInfo.Id = subnetReq.Name
	subnetInfo.Name = subnetReq.Name

	// Set the resource type
	parentResourceType := model.StrVNet
	resourceType := model.StrSubnet

	// Check if the subnet already exists
	exists, err := CheckChildResource(nsId, resourceType, vNetId, subnetInfo.Id)
	if exists {
		log.Error().Err(err).Msg("")
		err := fmt.Errorf("already exists, subnet: %s", subnetInfo.Id)
		return emptyRet, err
	}
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, apierr.Wrap(err, fmt.Sprintf("failed to check if the subnet (%s) exists or not", subnetInfo.Id))
	}

	// Set vNet and subnet keys
	vNetKey := common.GenResourceKey(nsId, parentResourceType, vNetId)
	subnetKey := common.GenChildResourceKey(nsId, resourceType, vNetId, subnetInfo.Id)

	// Read the saved vNet info
	vNetKv, exists, err := kvstore.GetKv(vNetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if !exists {
		err := fmt.Errorf("does not exist, vNet: %s", vNetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	// vNet object
	err = json.Unmarshal([]byte(vNetKv.Value), &vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Validate that the requested subnet can be added to the vNet
	err = ValidateSubnetReq(subnetReq, vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Set subnet object
	uid := common.GenUid()
	subnetInfo.Uid = uid
	subnetInfo.CspResourceName = uid
	subnetInfo.ResourceType = resourceType
	subnetInfo.ConnectionName = vNetInfo.ConnectionName
	subnetInfo.ConnectionConfig, err = common.GetConnConfig(subnetInfo.ConnectionName)
	if err != nil {
		err = fmt.Errorf("Cannot retrieve ConnectionConfig: %w", err)
		log.Error().Err(err).Msg("")
	}
	subnetInfo.CspVNetId = vNetInfo.CspResourceId
	subnetInfo.CspVNetName = vNetInfo.CspResourceName

	/*
	 *	Create a subnet
	 */

	// [Conditions] Mark subnet as not ready (creating) before calling Spider API
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonCreating, "Subnet creation in progress")
	model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionFalse, model.ReasonCreating, "")
	subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
	// Save the status
	val, err := json.Marshal(subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = kvstore.Put(subnetKey, string(val))
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// [Via Spider] Add subnet
	spReqt := spiderAddSubnetRequest{}
	spReqt.ConnectionName = vNetInfo.ConnectionName
	spReqt.IDTransformMode = "OFF"
	spReqt.ReqInfo.Name = subnetInfo.Uid
	spReqt.ReqInfo.Zone = subnetReq.Zone
	spReqt.ReqInfo.IPv4_CIDR = subnetReq.IPv4_CIDR

	client := clientManager.NewHttpClient()
	method := "POST"
	var spResp spiderVPCInfo

	// API to create a subnet
	url := fmt.Sprintf("%s/vpc/%s/subnet", model.SpiderRestUrl, vNetInfo.CspResourceName)

	log.Debug().Msgf("[Request to Spider] Creating Subnet: %s", url)

	restyResp, err := clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(spReqt),
		&spReqt,
		&spResp,
		clientManager.MediumDuration,
	)

	log.Trace().Msgf("[Response from Spider] Creating Subnet: %+v", spResp)

	if err = clientManager.HandleHttpResponse(restyResp, err); err != nil {
		log.Error().Err(err).Msg("")
		// Explicit HTTP error: delete local stub. Ambiguous error: retain Failed record.
		if isExplicitHttpError(restyResp) {
			if delErr := kvstore.Delete(subnetKey); delErr != nil {
				log.Warn().Err(delErr).Msgf("failed to delete subnet stub: %s", subnetInfo.Id)
			}
		} else {
			markSubnetCreateFailed(subnetKey, &subnetInfo, err)
		}
		return emptyRet, apierr.Wrap(err, fmt.Sprintf("failed to create subnet '%s'", subnetInfo.Id))
	}

	// Search the requested subnet in the response from the Spider
	for _, spSubnetInfo := range spResp.SubnetInfoList {
		if subnetInfo.Uid == spSubnetInfo.IId.NameId {
			// Set the subnet object with the response from the Spider
			subnetInfo.CspResourceId = spSubnetInfo.IId.SystemId
			subnetInfo.CspResourceName = spSubnetInfo.IId.NameId
			subnetInfo.IPv4_CIDR = spSubnetInfo.IPv4_CIDR
			subnetInfo.Zone = spSubnetInfo.Zone
			subnetInfo.KeyValueList = spSubnetInfo.KeyValueList
			break
		}
	}

	// [Conditions] Subnet creation succeeded → mark as ready and synced
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionTrue, model.ReasonAvailable, "")
	model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionTrue, model.ReasonAvailable, "")
	subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
	subnetInfo.SystemMessage = ""
	log.Debug().Msgf("Subnet created in CSP: id=%s, zone=%s, cidr=%s", subnetInfo.Id, subnetInfo.Zone, subnetInfo.IPv4_CIDR)
	log.Trace().Msgf("subnetInfo: %+v", subnetInfo)
	// Save subnet object into the key-value store
	subnetObj, marshalErr := json.Marshal(subnetInfo)
	if marshalErr != nil {
		log.Error().Err(marshalErr).Msg("")
		markSubnetCreateFailed(subnetKey, &subnetInfo, marshalErr)
		return emptyRet, marshalErr
	}
	if putErr := kvstore.Put(subnetKey, string(subnetObj)); putErr != nil {
		log.Error().Err(putErr).Msg("")
		markSubnetCreateFailed(subnetKey, &subnetInfo, putErr)
		return emptyRet, putErr
	}

	// Update and save vNet object
	vNetInfo.SubnetInfoList = append(vNetInfo.SubnetInfoList, subnetInfo)

	// [Conditions] Update VNet children status after subnet creation
	model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonAllReady, "")
	vNetInfo.Status = model.DeriveStatus(parentResourceType, vNetInfo.Conditions)

	log.Trace().Msgf("vNetInfo: %+v", vNetInfo)

	// Save vNet object into the key-value store
	vNetObj, vNetMarshalErr := json.Marshal(vNetInfo)
	if vNetMarshalErr != nil {
		log.Error().Err(vNetMarshalErr).Msg("")
		markSubnetCreateFailed(subnetKey, &subnetInfo, vNetMarshalErr)
		return emptyRet, vNetMarshalErr
	}
	if putErr := PutResourceObject(vNetKey, vNetObj); putErr != nil {
		log.Error().Err(putErr).Msg("")
		markSubnetCreateFailed(subnetKey, &subnetInfo, putErr)
		return emptyRet, putErr
	}

	// Store subnet label (best-effort after core KV persistence)
	labels := map[string]string{
		model.LabelManager:         model.StrManager,
		model.LabelNamespace:       nsId,
		model.LabelLabelType:       model.StrSubnet,
		model.LabelId:              subnetInfo.Id,
		model.LabelName:            subnetInfo.Name,
		model.LabelUid:             subnetInfo.Uid,
		model.LabelCspResourceId:   subnetInfo.CspResourceId,
		model.LabelCspResourceName: subnetInfo.CspResourceName,
		model.LabelIpv4_CIDR:       subnetInfo.IPv4_CIDR,
		model.LabelZone:            subnetInfo.Zone,
		model.LabelVNetId:          vNetInfo.Id,
		model.LabelCspVNetId:       vNetInfo.CspResourceId,
		model.LabelCspVNetName:     vNetInfo.CspResourceName,
		model.LabelDescription:     subnetInfo.Description,
		model.LabelConnectionName:  subnetInfo.ConnectionName,
	}
	if lblErr := label.CreateOrUpdateLabel(ctx, model.StrSubnet, uid, subnetKey, labels); lblErr != nil {
		log.Warn().Err(lblErr).Msgf("failed to store label for subnet '%s' (continuing)", subnetInfo.Id)
	}

	log.Info().Msgf("Subnet created: id=%s, cidr=%s, zone=%s", subnetInfo.Id, subnetInfo.IPv4_CIDR, subnetInfo.Zone)
	return subnetInfo, nil
}

// GetSubnet
func GetSubnet(nsId string, vNetId string, subnetId string) (model.SubnetInfo, error) {
	log.Debug().Msg("GetSubnet")

	// subnet objects
	var emptyRet model.SubnetInfo
	var subnetInfo model.SubnetInfo

	/*
	 *	Validate the input parameters
	 */

	// Validate the input parameters
	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(subnetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	/*
	 *	Get the subnet info
	 */

	// Set the resource type
	// parentResourceType := model.StrVNet
	resourceType := model.StrSubnet

	// Set a key for the subnet object
	// vNetKey := common.GenResourceKey(nsId, parentResourceType, vNetId)
	subnetKey := common.GenChildResourceKey(nsId, resourceType, vNetId, subnetId)

	// // Read the saved vNet info
	// vNetKv, err := kvstore.GetKv(vNetKey)
	// if err != nil {
	// 	log.Error().Err(err).Msg("")
	// 	return emptyRet, err
	// }
	// if vNetKv == (kvstore.KeyValue{}) {
	// 	err := fmt.Errorf("does not exist, vNet: %s", vNetId)
	// 	log.Error().Err(err).Msg("")
	// 	return emptyRet, err
	// }
	// // vNet object
	// err = json.Unmarshal([]byte(vNetKv.Value), &vNetInfo)
	// if err != nil {
	// 	log.Error().Err(err).Msg("")
	// 	return emptyRet, err
	// }

	// Read the stored subnet info
	subnetKeyValue, exists, err := kvstore.GetKv(subnetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if !exists {
		err := fmt.Errorf("does not exist, subnet: %s", subnetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// subnet object
	err = json.Unmarshal([]byte(subnetKeyValue.Value), &subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	return subnetInfo, nil
}

// ListSubnet
func ListSubnet(nsId string, vNetId string) ([]model.SubnetInfo, error) {
	log.Debug().Msg("ListSubnet")

	// subnet objects
	var emptyRet []model.SubnetInfo
	var subnetInfoList []model.SubnetInfo

	/*
	 *	Validate the input parameters
	 */

	// Validate the input parameters
	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	/*
	 *	Get the subnet info list
	 */

	// Use the GetVNet function to get the subnets info
	vNetInfo, err := GetVNet(nsId, vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	subnetInfoList = append(subnetInfoList, vNetInfo.SubnetInfoList...)

	return subnetInfoList, nil
}

// markSubnetCreateFailed persists the subnet as Failed(CreationFailed).
func markSubnetCreateFailed(subnetKey string, subnetInfo *model.SubnetInfo, cause error) {
	log.Error().Err(cause).Msg("")
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonCreationFailed, cause.Error())
	subnetInfo.Status = model.DeriveStatus(model.StrSubnet, subnetInfo.Conditions)
	subnetInfo.SystemMessage = cause.Error()
	if failVal, marshalErr := json.Marshal(subnetInfo); marshalErr == nil {
		_ = kvstore.Put(subnetKey, string(failVal))
	}
}

// SubnetPresentOnCsp checks whether a subnet still exists on the CSP via /allvpcinfo
// (scanning both Mapped and OnlyCSP VPCs) or KT custom tiers.
func SubnetPresentOnCsp(subnetInfo model.SubnetInfo) (bool, error) {
	connConfig, err := common.GetConnConfig(subnetInfo.ConnectionName)
	if err == nil && strings.EqualFold(connConfig.ProviderName, csptypes.KT) {
		ctx := context.WithValue(context.Background(), model.CtxKeyCredentialHolder, connConfig.CredentialHolder)
		tiers, terr := ktcsp.ListCustomTiers(ctx, connConfig.RegionZoneInfo.AssignedRegion, connConfig.RegionZoneInfo.AssignedZone)
		if terr != nil {
			return false, terr
		}
		if _, ok := tiers[subnetInfo.CspResourceId]; ok {
			return true, nil
		}
		for id, name := range tiers {
			if name == subnetInfo.CspResourceName || id == subnetInfo.CspResourceName {
				return true, nil
			}
		}
		return false, nil
	}

	// ConnectionName is in the query string, so InvalidateGetCache clears only this connection.
	url := fmt.Sprintf("%s/allvpcinfo?ConnectionName=%s", model.SpiderRestUrl, subnetInfo.ConnectionName)
	clientManager.InvalidateGetCache(url, nil)
	client := clientManager.NewHttpClient()
	client.SetAllowGetMethodPayload(true)
	noBody := clientManager.NoBody
	var callResult model.SpiderAllVpcInfoWrapper
	_, err = clientManager.ExecuteHttpRequest(
		client, "GET", url, nil,
		clientManager.SetUseBody(noBody), &noBody, &callResult, clientManager.MediumDuration,
	)
	if err != nil {
		return false, err
	}
	checkList := func(vpcs []model.SpiderVpcInfo) bool {
		for _, vpc := range vpcs {
			vpcMatch := (subnetInfo.CspVNetId != "" && vpc.IId.SystemId == subnetInfo.CspVNetId) ||
				(subnetInfo.CspVNetName != "" && vpc.IId.NameId == subnetInfo.CspVNetName)
			if !vpcMatch {
				continue
			}
			for _, sub := range vpc.SubnetInfoList {
				if (subnetInfo.CspResourceId != "" && sub.IId.SystemId == subnetInfo.CspResourceId) ||
					(subnetInfo.CspResourceName != "" && sub.IId.NameId == subnetInfo.CspResourceName) {
					return true
				}
			}
		}
		return false
	}
	return checkList(callResult.AllListInfo.MappedInfoList) || checkList(callResult.AllListInfo.OnlyCSPInfoList), nil
}

// markSubnetDeleteFailed persists the subnet as Failed(DeletionFailed).
func markSubnetDeleteFailed(nsId, vNetId, subnetId, subnetKey string, subnetInfo *model.SubnetInfo, cause error) {
	log.Error().Err(cause).Msg("")
	// [Conditions] Deletion failed → mark as Failed to prevent stuck state
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeletionFailed, cause.Error())
	subnetInfo.Status = model.DeriveStatus(model.StrSubnet, subnetInfo.Conditions)
	subnetInfo.SystemMessage = cause.Error()
	if failVal, marshalErr := json.Marshal(subnetInfo); marshalErr == nil {
		_ = kvstore.Put(subnetKey, string(failVal))
	}
}

// DeleteSubnet deletes and returns the result
func DeleteSubnet(nsId string, vNetId string, subnetId string, actionParam string) (model.SimpleMsg, error) {
	log.Info().Msg("DeleteSubnet")

	// subnet objects
	var emptyRet model.SimpleMsg
	var ret model.SimpleMsg

	/*
	 *	Validate the input parameters
	 */

	// Validate the input parameters
	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(subnetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	action, vaild := ParseNetworkAction(actionParam)

	// Validate options: withSubnets
	if !vaild {
		errMsg := fmt.Errorf("invalid action (%s)", action)
		log.Warn().Msg(errMsg.Error())
		return emptyRet, errMsg
	}

	// Set the resource type
	parentResourceType := model.StrVNet
	resourceType := model.StrSubnet

	// Set a key for the subnet object
	vNetKey := common.GenResourceKey(nsId, parentResourceType, vNetId)
	subnetKey := common.GenChildResourceKey(nsId, resourceType, vNetId, subnetId)

	// Read the stored vNet info
	vNetKv, exists, err := kvstore.GetKv(vNetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if !exists {
		err := fmt.Errorf("does not exist, vNet: %s", vNetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	// vNet object
	var vNetInfo model.VNetInfo
	err = json.Unmarshal([]byte(vNetKv.Value), &vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Read the stored subnet info
	subnetKeyValue, exists, err := kvstore.GetKv(subnetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if !exists {
		err := fmt.Errorf("does not exist, subnet: %s", subnetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	// subnet object
	var subnetInfo model.SubnetInfo
	err = json.Unmarshal([]byte(subnetKeyValue.Value), &subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Todo: Check if the subnet is being used by any resouces, such as virtual machines, gateways, etc.
	// Check if the subnet is being used by any VMs
	if action == ActionNone {
		inUse, err := CheckSubnetInUseByNodes(nsId, vNetId, subnetId)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to check subnet usage, but continuing with deletion")
		}
		if inUse {
			return emptyRet, fmt.Errorf("cannot delete subnet (%s): currently referenced by VMs; use action=force", subnetId)
		}
	}

	/*
	 *	Delete the subnet
	 */

	// [Conditions] Mark subnet as not ready (deleting) before calling Spider API
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeleting, "Subnet deletion in progress")
	subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
	subnetInfo.SystemMessage = ""
	// Save the status
	val, err := json.Marshal(subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = kvstore.Put(subnetKey, string(val))
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// [Via Spider] Delete the subnet
	spReqt := spiderSubnetRemoveReq{}
	spReqt.ConnectionName = subnetInfo.ConnectionName

	// API to delete a subnet
	url := fmt.Sprintf("%s/vpc/%s/subnet/%s", model.SpiderRestUrl, subnetInfo.CspVNetName, subnetInfo.CspResourceName)
	queryParams := ""
	if action == ActionForce {
		queryParams = "?force=true"
	}
	url += queryParams

	method := "DELETE"
	trials := 2
	seconds := uint64(3)
	ok := false
	was404 := false

	// Retry loop: handles transient network/transport errors and, less commonly
	// for subnets, transient Result:false responses (e.g. rate-limiting, 503).
	for i := range trials {
		// On the second attempt, wait before retrying to avoid hammering the CSP.
		if i > 0 {
			log.Warn().Msgf("Retrying to delete subnet (%s) after %d seconds...", subnetInfo.Id, seconds)
			time.Sleep(time.Duration(seconds) * time.Second)
		}

		log.Debug().Msgf("[Request to Spider] Deleting Subnet: %s", url)

		var spResp spiderBooleanInfoResp // response body: {"Result":"true"|"false"}
		client := clientManager.NewHttpClient()

		// try to delete the subnet via Spider API; if it fails due to a transient error, the loop will retry once.
		restyResp, callErr := clientManager.ExecuteHttpRequest(
			client,
			method,
			url,
			nil,
			clientManager.SetUseBody(spReqt),
			&spReqt,
			&spResp,
			clientManager.MediumDuration,
		)
		err = clientManager.HandleHttpResponse(restyResp, callErr) // normalize HTTP error into err

		log.Trace().Msgf("[Response from Spider] Deleting Subnet: %+v", spResp)

		if err != nil {
			if apierr.IsNotFound(err) {
				// 404: verify actual CSP absence below before purging metadata.
				log.Info().Msgf("Subnet (%s) not found via Spider, verifying CSP absence", subnetInfo.Id)
				was404 = true
				ok = true
				err = nil
				break
			}
			// Other errors (5xx, transport failure): log and retry.
			log.Warn().Err(err).Msg("")
			continue
		}
		// Parse Spider's boolean result field ("true" or "false").
		ok, err = strconv.ParseBool(spResp.Result)
		if err != nil {
			// Unexpected response format — retry.
			log.Error().Err(err).Msg("")
			continue
		}
		if ok {
			break // Result:true — Spider confirmed deletion; exit loop immediately.
		}
		// Result:false — deletion rejected (e.g. VM dependency); retry once.
	}

	// Check final result after all trials
	if err != nil {
		// A network/transport error persisted through all retries.
		markSubnetDeleteFailed(nsId, vNetId, subnetId, subnetKey, &subnetInfo, err)
		wrapped := apierr.Wrap(err, fmt.Sprintf("failed to delete subnet '%s'", subnetInfo.Id))
		if action != ActionForce {
			return emptyRet, fmt.Errorf("%v (%w)", wrapped, ErrDeletionUnconfirmed)
		}
		return emptyRet, wrapped
	}
	if !ok {
		// Spider returned Result:false on every attempt — treat as a hard deletion failure.
		delErr := fmt.Errorf("failed to delete the subnet (%s)", subnetInfo.Id)
		markSubnetDeleteFailed(nsId, vNetId, subnetId, subnetKey, &subnetInfo, delErr)
		if action != ActionForce {
			return emptyRet, fmt.Errorf("%v (%w)", delErr, ErrDeletionUnconfirmed)
		}
		return emptyRet, delErr
	}

	// Result:true — Spider confirmed deletion. Poll via Spider GET to wait for
	// CSP-side async propagation; some CSPs delete asynchronously so the resource
	// may still be visible briefly after Spider reports success (eventual consistency).
	verifyURL := fmt.Sprintf("%s/vpc/%s/subnet/%s?ConnectionName=%s",
		model.SpiderRestUrl, subnetInfo.CspVNetName, subnetInfo.CspResourceName, subnetInfo.ConnectionName)
	subnetDeleted, verifyErr := PollResourceDeletedViaSpider(verifyURL, nil, DefaultPollMaxAttempts, DefaultPollInterval)
	if action != ActionForce && (!subnetDeleted || was404) {
		present, gateErr := SubnetPresentOnCsp(subnetInfo)
		if gateErr != nil || present {
			cause := fmt.Errorf("subnet (%s) still exists on the CSP after DELETE; record retained — retry, or delete with action=force (%w)", subnetInfo.Id, ErrDeletionUnconfirmed)
			if gateErr != nil {
				cause = fmt.Errorf("subnet (%s) deletion unconfirmed: CSP existence check failed: %w (%w)", subnetInfo.Id, gateErr, ErrDeletionUnconfirmed)
			}
			markSubnetDeleteFailed(nsId, vNetId, subnetId, subnetKey, &subnetInfo, cause)
			return emptyRet, cause
		}
		if verifyErr != nil {
			log.Warn().Err(verifyErr).Msgf("subnet (%s): GET inconclusive, but CSP enumeration confirmed absence", subnetInfo.Id)
		}
	}

	err = kvstore.Delete(subnetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Update the vNet info
	for i, s := range vNetInfo.SubnetInfoList {
		if s.Id == subnetId {
			vNetInfo.SubnetInfoList = append(vNetInfo.SubnetInfoList[:i], vNetInfo.SubnetInfoList[i+1:]...)
			break
		}
	}
	// [Conditions] Update VNet children status after subnet deletion
	hasSubnets := len(vNetInfo.SubnetInfoList) > 0
	if hasSubnets {
		model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonAllReady, "")
	} else {
		model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonNoChildren, "")
	}
	vNetInfo.Status = model.DeriveStatus(parentResourceType, vNetInfo.Conditions)

	// Save the updated vNet info
	val, err = json.Marshal(vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = PutResourceObject(vNetKey, val)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Store label info using CreateOrUpdateLabel
	// labels := map[string]string{
	// 	model.LabelManager:  model.StrManager,
	// 	"namespace": nsId,
	// }
	err = label.DeleteLabelObject(model.StrSubnet, subnetInfo.Uid)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if subnetInfo.CspResourceName != "" && subnetInfo.CspResourceName != subnetInfo.Uid {
		_ = label.DeleteLabelObject(model.StrSubnet, subnetInfo.CspResourceName)
	}

	log.Info().Msgf("Subnet (%s) has been deleted", subnetId)

	// [Output] the message
	ret.Message = fmt.Sprintf("the subnet (%s) has been deleted", subnetId)

	return ret, nil
}

// SubnetSyncSummary holds counts of outcomes from a single SyncSubnetsForVNet call.
type SubnetSyncSummary struct {
	Total    int // total TB-registered subnets examined
	NoAction int // exist and consistent; no change needed
	Restored int // restored from a terminal-failure state (e.g., DeletionFailed)
	Cleaned  int // removed from TB (spiderOnly or absent on CSP)
	CspOnly  int // CSP resource exists but Spider IID was lost; TB metadata preserved
	Errors   int // subnets that could not be processed
}

// SyncSubnetsForVNet iterates TB-registered subnets under a VPC and reconciles each one.
// TB metadata is the source of truth; resources that exist in CSP/Spider but are not
// registered in TB are not in scope for this reconciliation pass.
// subnetKvList: raw KV entries from kvstore.GetKvList(vNetKey + "/subnet").
// status: optional pre-fetched subnet status; passed through to syncSubnetState.
func SyncSubnetsForVNet(nsId string, subnetKvList []kvstore.KeyValue, vNetInfo *model.VNetInfo, status *model.CspResourceStatusResponse) (SubnetSyncSummary, error) {
	log.Info().Msg("SyncSubnetsForVNet")
	var summary SubnetSyncSummary

	for _, subnetKv := range subnetKvList {
		summary.Total++
		var subnetInfo model.SubnetInfo
		if uErr := json.Unmarshal([]byte(subnetKv.Value), &subnetInfo); uErr != nil {
			log.Warn().Err(uErr).Msg("failed to unmarshal subnet info; skipping")
			summary.Errors++
			continue
		}
		log.Trace().Msgf("subnetInfo: %+v", subnetInfo)
		msg, sErr := syncSubnetState(nsId, &subnetInfo, vNetInfo, status)
		if sErr != nil {
			log.Warn().Err(sErr).Msg("")
			summary.Errors++
			continue
		}
		switch {
		case strings.Contains(msg.Message, "restored"):
			summary.Restored++
		case strings.Contains(msg.Message, "no action needed"):
			summary.NoAction++
		case strings.Contains(msg.Message, "cspOnly"):
			summary.CspOnly++
		default:
			// "has been reconciled" → cleaned (spiderOnly or absent)
			summary.Cleaned++
		}
	}
	return summary, nil
}

// syncSubnetState checks if the CSP/Spider subnet still exists and reconciles metadata accordingly.
// Called exclusively by the reconciler via syncSubnetsForVNet, which guarantees
// nsId, subnetInfo and vNetInfo are valid.
// optPreloadedSubnetStatus: optional pre-fetched subnet status; if nil, will be fetched internally.
func syncSubnetState(nsId string, subnetInfo *model.SubnetInfo, vNetInfo *model.VNetInfo, optPreloadedSubnetStatus *model.CspResourceStatusResponse) (model.SimpleMsg, error) {
	// log.Info().Msg("syncSubnetState")

	/*
	 *	[NOTE]
	 *	"Sync" checks whether the CSP/Spider resource still exists.
	 *	If the resource is gone, it removes orphaned Tumblebug metadata.
	 *	If the resource still exists, it keeps the metadata intact.
	 */

	// subnet objects
	var emptyRet model.SimpleMsg
	var ret model.SimpleMsg

	// Set the resource type
	parentResourceType := model.StrVNet
	resourceType := model.StrSubnet

	// Caller (reconciler) is responsible for passing valid, non-nil structs.
	if subnetInfo == nil {
		return emptyRet, fmt.Errorf("subnetInfo must not be nil")
	}
	if vNetInfo == nil {
		return emptyRet, fmt.Errorf("vNetInfo must not be nil")
	}

	// Set a key for the vNet object (always valid; vNetInfo is guaranteed non-nil).
	vNetKey := common.GenResourceKey(nsId, parentResourceType, vNetInfo.Id)
	// subnetKey is only valid for TB-registered subnets (subnetInfo.Id != "").
	// For externally created (CspOnly) subnets, subnetInfo.Id is empty and no kvstore key exists.
	var subnetKey string
	if subnetInfo.Id != "" {
		subnetKey = common.GenChildResourceKey(nsId, resourceType, vNetInfo.Id, subnetInfo.Id)
	}

	/*
	 *	Reconcile the subnet info
	 */

	// [Via Spider] Get subnet resource status to determine the exact Spider/CSP state.
	var subnetStatusResp model.CspResourceStatusResponse
	if optPreloadedSubnetStatus != nil && len(optPreloadedSubnetStatus.AllList.MappedList) > 0 {
		// Use preloaded status if available
		subnetStatusResp = *optPreloadedSubnetStatus
		log.Debug().Msgf("Using preloaded subnet status for reconciliation (connection: %s)", subnetInfo.ConnectionName)
	} else {
		// No preloaded status, fetch from Spider
		log.Debug().Msgf("[Request to Spider] Getting subnet resource status for connection: %s", subnetInfo.ConnectionName)
		var err error
		subnetStatusResp, err = GetCspResourceStatus(subnetInfo.ConnectionName, model.StrSubnet)
		if err != nil {
			log.Error().Err(err).Msg("failed to get subnet resource status from Spider, skipping reconciliation")
			return emptyRet, apierr.Wrap(err, fmt.Sprintf("failed to reconcile subnet '%s'", subnetInfo.Id))
		}
	}

	subnetSyncState := GetResourceSyncState(subnetInfo.CspResourceName, subnetInfo.CspResourceId, subnetStatusResp)
	log.Debug().Msgf("Subnet '%s' sync state: %q", subnetInfo.CspResourceName, subnetSyncState)

	switch {
	case (subnetSyncState == model.SyncStateInSync || subnetSyncState == model.SyncStateSpMetaMissing) &&
		model.ShouldRestoreToAvailable(subnetInfo.Conditions):
		prevReason, prevMessage := "", ""
		if r := model.GetCondition(subnetInfo.Conditions, model.ConditionReady); r != nil {
			prevReason = r.Reason
			prevMessage = r.Message
		}
		restoredMsg := fmt.Sprintf("Restored from %s; CSP resource exists", prevReason)
		if prevMessage != "" {
			restoredMsg = fmt.Sprintf("%s (previous failure: %s)", restoredMsg, prevMessage)
		}
		model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionTrue, model.ReasonRestored, restoredMsg)
		model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionTrue, model.ReasonAvailable, "Resource is in sync across all layers")
		subnetInfo.SystemMessage = ""
		ret.Message = fmt.Sprintf("subnet (%s) status restored to Available from %s; CSP resource exists", subnetInfo.Id, prevReason)

	case subnetSyncState == model.SyncStateCspResourceMissing || subnetSyncState == model.SyncStateTbMetaOnly:
		msg := "Resource missing on CSP provider"
		if subnetSyncState == model.SyncStateTbMetaOnly {
			msg = "Ghost metadata: resource absent on Spider and CSP"
		}
		model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, string(subnetSyncState), msg)
		model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionFalse, string(subnetSyncState), msg)
		subnetInfo.SystemMessage = "Reconcile Diagnostic: " + msg
		ret.Message = fmt.Sprintf("subnet (%s) missing on CSP; marked as Failed", subnetInfo.Id)

	case subnetSyncState == model.SyncStateSpMetaMissing:
		// Not authorized to restore — record the diagnosis only; Ready/Status/SystemMessage stay untouched.
		model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionFalse, string(subnetSyncState), "Spider metadata missing; TB metadata preserved")
		ret.Message = fmt.Sprintf("subnet (%s) exists on CSP; metadata is consistent (no action needed)", subnetInfo.Id)

	default: // SyncStateInSync, not authorized to restore
		model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionTrue, model.ReasonAvailable, "Resource is in sync across all layers")
		if model.GetCondition(subnetInfo.Conditions, model.ConditionReady) == nil {
			model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionTrue, model.ReasonAvailable, "")
		}
		ret.Message = fmt.Sprintf("subnet (%s) exists on CSP; metadata is consistent (no action needed)", subnetInfo.Id)
	}
	subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)

	// Persist updated subnet info in KV store
	if subnetKey != "" {
		if sVal, mErr := json.Marshal(subnetInfo); mErr == nil {
			if pErr := kvstore.Put(subnetKey, string(sVal)); pErr != nil {
				log.Warn().Err(pErr).Msg("failed to persist updated subnet info")
			}
		}
	}

	// Update SubnetInfoList in parent vNetInfo and recompute ChildrenReady
	hasSubnetFailures := false
	for i, s := range vNetInfo.SubnetInfoList {
		if s.Id == subnetInfo.Id {
			vNetInfo.SubnetInfoList[i] = *subnetInfo
		}
		if vNetInfo.SubnetInfoList[i].Status == model.ResourceStatusFailed {
			hasSubnetFailures = true
		}
	}

	if hasSubnetFailures {
		model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionFalse, model.ReasonSubnetFailed, "One or more child subnets missing or failed")
	} else if len(vNetInfo.SubnetInfoList) > 0 {
		model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonAllReady, "")
	} else {
		model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonNoChildren, "")
	}
	vNetInfo.Status = model.DeriveStatus(parentResourceType, vNetInfo.Conditions)

	if vVal, vmErr := json.Marshal(vNetInfo); vmErr == nil {
		if vpErr := PutResourceObject(vNetKey, vVal); vpErr != nil {
			log.Warn().Err(vpErr).Msg("failed to persist updated vNet info after subnet reconcile")
		}
	}

	return ret, nil
}

func RegisterSubnet(ctx context.Context, nsId string, vNetId string, subnetReq *model.RegisterSubnetReq) (model.SubnetInfo, error) {
	log.Info().Msg("RegisterSubnet")

	// subnet objects
	var emptyRet model.SubnetInfo
	var vNetInfo model.VNetInfo
	var subnetInfo model.SubnetInfo
	var err error = nil

	/*
	 *	Validate the input parameters
	 */

	// Validate the input parameters
	err = common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = validate.Struct(subnetReq)
	if err != nil {
		if _, ok := err.(*validator.InvalidValidationError); ok {
			log.Error().Err(err).Msg("")
			return emptyRet, err
		}

		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Set the subnet object
	subnetInfo.Id = subnetReq.Name
	subnetInfo.Name = subnetReq.Name

	// Set the resource type
	parentResourceType := model.StrVNet
	resourceType := model.StrSubnet
	subnetInfo.ResourceType = resourceType

	// Check if the subnet already exists
	exists, err := CheckChildResource(nsId, resourceType, vNetId, subnetInfo.Id)
	if exists {
		log.Error().Err(err).Msg("")
		err := fmt.Errorf("already exists, subnet: %s", subnetInfo.Id)
		return emptyRet, err
	}
	if err != nil {
		log.Error().Err(err).Msg("")
		err := fmt.Errorf("failed to check if the subnet (%s) exists or not", subnetInfo.Id)
		return emptyRet, err
	}

	// Set vNet and subnet keys
	vNetKey := common.GenResourceKey(nsId, parentResourceType, vNetId)
	subnetKey := common.GenChildResourceKey(nsId, resourceType, vNetId, subnetInfo.Id)

	// Read the saved vNet info
	vNetKv, exists, err := kvstore.GetKv(vNetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if !exists {
		err := fmt.Errorf("does not exist, vNet: %s", vNetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	// vNet object
	err = json.Unmarshal([]byte(vNetKv.Value), &vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Set subnet object
	uid := common.GenUid()
	subnetInfo.Uid = uid
	subnetInfo.ConnectionName = vNetInfo.ConnectionName
	subnetInfo.CspVNetId = vNetInfo.CspResourceId
	subnetInfo.CspVNetName = vNetInfo.CspResourceName

	/*
	 *	Register a subnet
	 */

	// [Conditions] Mark subnet as not ready (registering) before calling Spider API
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonRegistering, "Subnet registration in progress")
	model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionFalse, model.ReasonRegistering, "")
	subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
	// Save the status
	val, err := json.Marshal(subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = kvstore.Put(subnetKey, string(val))
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// [Via Spider] Register subnet
	spReqt := spiderSubnetRegisterRequest{}
	spReqt.ConnectionName = subnetReq.ConnectionName
	spReqt.ReqInfo.Name = uid
	spReqt.ReqInfo.VPCName = vNetInfo.CspResourceName
	spReqt.ReqInfo.Zone = subnetReq.Zone
	spReqt.ReqInfo.CSPId = subnetReq.CspResourceId

	client := clientManager.NewHttpClient()
	method := "POST"
	var spResp spiderSubnetInfo

	// API to register a subnet from CSP
	url := fmt.Sprintf("%s/regsubnet", model.SpiderRestUrl)
	// [Note] Spider doesn't provide "GET /vpc{VPCName}/subnet" API

	log.Debug().Msgf("[Request to Spider] Registering Subnet: %s", url)

	// Defer function to ensure cleanup object
	defer func() {
		// Only if this operation fails, the subnet will be deleted
		if err != nil && subnetInfo.Status == model.NetworkStatusRegistering {
			if subnetInfo.CspResourceId == "" { // Delete the saved the subnet info
				log.Warn().Msgf("failed to create subnet, cleaning up the subnet info: %v", subnetInfo.Id)
				deleteErr := kvstore.Delete(subnetKey)
				if deleteErr != nil {
					log.Warn().Err(deleteErr).Msgf("failed to delete the subnet info: %v from kvstore", subnetInfo.Id)
				}
			}
			// todo: check if the following operation is obviously required or not
			// else { // Delete the subnet from the CSP
			// 	// [Via Spider] Delete the subnet
			// 	_, deregisterErr := DeregisterSubnet(nsId, vNetId, subnetInfo.Id)
			// 	if deregisterErr != nil {
			// 		log.Warn().Err(err).Msgf("failed to deregister the subnet: %v from CSP", subnetInfo.Id)
			// 	}
			// }
		}
	}()

	restyResp, err := clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(spReqt),
		&spReqt,
		&spResp,
		clientManager.MediumDuration,
	)

	log.Trace().Msgf("[Response from Spider] Registering Subnet: %+v", spResp)

	if err = clientManager.HandleHttpResponse(restyResp, err); err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, apierr.Wrap(err, fmt.Sprintf("failed to register subnet '%s'", subnetInfo.Id))
	}

	// Set the subbet object with the response from the Spider
	subnetInfo.CspResourceId = spResp.IId.SystemId
	subnetInfo.CspResourceName = spResp.IId.NameId
	subnetInfo.IPv4_CIDR = spResp.IPv4_CIDR
	subnetInfo.Zone = spResp.Zone
	subnetInfo.KeyValueList = spResp.KeyValueList

	// [Conditions] Subnet registration succeeded → mark as ready and synced
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionTrue, model.ReasonAvailable, "")
	model.SetCondition(&subnetInfo.Conditions, model.ConditionSynced, model.ConditionTrue, model.ReasonAvailable, "")
	subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
	subnetInfo.SystemMessage = ""

	log.Debug().Msgf("Subnet registered: id=%s, zone=%s, cidr=%s", subnetInfo.Id, subnetInfo.Zone, subnetInfo.IPv4_CIDR)
	log.Trace().Msgf("subnetInfo: %+v", subnetInfo)

	// Save subnet object into the key-value store
	subnetObj, err := json.Marshal(subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = kvstore.Put(subnetKey, string(subnetObj))
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Update and save vNet object
	vNetInfo.SubnetInfoList = append(vNetInfo.SubnetInfoList, subnetInfo)

	// [Conditions] Update VNet children status after subnet registration
	model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonAllReady, "")
	vNetInfo.Status = model.DeriveStatus(parentResourceType, vNetInfo.Conditions)

	log.Trace().Msgf("vNetInfo: %+v", vNetInfo)

	// Save vNet object into the key-value store
	vNetObj, err := json.Marshal(vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = PutResourceObject(vNetKey, vNetObj)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Store label info using CreateOrUpdateLabel
	labels := map[string]string{
		model.LabelManager:         model.StrManager,
		model.LabelNamespace:       nsId,
		model.LabelLabelType:       model.StrSubnet,
		model.LabelId:              subnetInfo.Id,
		model.LabelName:            subnetInfo.Name,
		model.LabelUid:             subnetInfo.Uid,
		model.LabelCspResourceId:   subnetInfo.CspResourceId,
		model.LabelCspResourceName: subnetInfo.CspResourceName,
		model.LabelIpv4_CIDR:       subnetInfo.IPv4_CIDR,
		model.LabelZone:            subnetInfo.Zone,
		model.LabelVNetId:          vNetInfo.Id,
		model.LabelCspVNetId:       vNetInfo.CspResourceId,
		model.LabelCspVNetName:     vNetInfo.CspResourceName,
		model.LabelDescription:     subnetInfo.Description,
		model.LabelConnectionName:  subnetInfo.ConnectionName,
	}
	err = label.CreateOrUpdateLabel(ctx, model.StrSubnet, uid, vNetKey, labels)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	log.Info().Msgf("Subnet registered: id=%s, cidr=%s, zone=%s", subnetInfo.Id, subnetInfo.IPv4_CIDR, subnetInfo.Zone)
	return subnetInfo, nil
}

// DeregisterSubnet deregister subnet and returns the result
func DeregisterSubnet(nsId string, vNetId string, subnetId string) (model.SimpleMsg, error) {
	log.Info().Msg("DeregisterSubnet")

	// subnet objects
	var emptyRet model.SimpleMsg
	var ret model.SimpleMsg

	/*
	 *	Validate the input parameters
	 */

	// Validate the input parameters
	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(vNetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = common.CheckString(subnetId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Set the resource type
	parentResourceType := model.StrVNet
	resourceType := model.StrSubnet

	// Set a key for the subnet object
	vNetKey := common.GenResourceKey(nsId, parentResourceType, vNetId)
	subnetKey := common.GenChildResourceKey(nsId, resourceType, vNetId, subnetId)

	// Read the saved vNet info
	vNetKv, exists, err := kvstore.GetKv(vNetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if !exists {
		err := fmt.Errorf("does not exist, vNet: %s", vNetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	// vNet object
	var vNetInfo model.VNetInfo
	err = json.Unmarshal([]byte(vNetKv.Value), &vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Read the stored subnet info
	subnetKv, exists, err := kvstore.GetKv(subnetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if !exists {
		err := fmt.Errorf("does not exist, subnet: %s", subnetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	// subnet object
	var subnetInfo model.SubnetInfo
	err = json.Unmarshal([]byte(subnetKv.Value), &subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Check if the subnet is being used by any VMs
	inUse, err := CheckSubnetInUseByNodes(nsId, vNetId, subnetId)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to check subnet usage, but continuing with deregistration")
	}
	if inUse {
		err := fmt.Errorf("cannot deregister subnet (%s): currently referenced by VMs", subnetId)
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	/*
	 *	Deregister the subnet
	 */

	// [Conditions] Mark subnet as not ready (deregistering) before calling Spider API
	model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeregistering, "Subnet deregistration in progress")
	subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
	subnetInfo.SystemMessage = ""
	// Save the status
	val, err := json.Marshal(subnetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = kvstore.Put(subnetKey, string(val))
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// [Via Spider] Deregister the subnet
	spReqt := spiderSubnetUnregisterRequest{}
	spReqt.ConnectionName = subnetInfo.ConnectionName
	spReqt.ReqInfo.VPCName = subnetInfo.CspVNetName

	// API to deregister subnet
	url := fmt.Sprintf("%s/regsubnet/%s", model.SpiderRestUrl, subnetInfo.CspResourceName)

	log.Debug().Msgf("[Request to Spider] Deregistering Subnet: %s", url)

	var spResp spiderBooleanInfoResp

	client := clientManager.NewHttpClient()
	method := "DELETE"

	restyResp, err := clientManager.ExecuteHttpRequest(
		client,
		method,
		url,
		nil,
		clientManager.SetUseBody(spReqt),
		&spReqt,
		&spResp,
		clientManager.MediumDuration,
	)
	// restyResp is captured so HandleHttpResponse can wrap the error with the
	// HTTP status code; this lets apierr.IsNotFound use the status code
	// as a secondary signal when the error message alone is ambiguous.
	err = clientManager.HandleHttpResponse(restyResp, err)

	log.Trace().Msgf("[Response from Spider] Deregistering Subnet: %+v", spResp)

	if err != nil {
		if apierr.IsNotFound(err) {
			// Resource already gone from Spider (not found)
			// Proceed with local cleanup (same as success path)
			log.Info().Msgf("Subnet (%s) not found on Spider, proceeding with local cleanup", subnetInfo.Id)
		} else {
			log.Error().Err(err).Msg("")
			// [Conditions] Deregistration failed → mark as Failed to prevent stuck state
			model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeregisterFailed, err.Error())
			subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
			subnetInfo.SystemMessage = err.Error()
			failVal, marshalErr := json.Marshal(subnetInfo)
			if marshalErr == nil {
				_ = kvstore.Put(subnetKey, string(failVal))
			}
			return emptyRet, apierr.Wrap(err, fmt.Sprintf("failed to deregister subnet '%s'", subnetInfo.Id))
		}
	} else {
		ok, err := strconv.ParseBool(spResp.Result)
		if err != nil {
			log.Error().Err(err).Msg("")
			// [Conditions] Deregistration failed → mark as Failed to prevent stuck state
			model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeregisterFailed, err.Error())
			subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
			subnetInfo.SystemMessage = err.Error()
			failVal, marshalErr := json.Marshal(subnetInfo)
			if marshalErr == nil {
				_ = kvstore.Put(subnetKey, string(failVal))
			}
			return emptyRet, err
		}
		if !ok {
			err := fmt.Errorf("failed to deregister the subnet (%s)", subnetId)
			log.Error().Err(err).Msg("")
			// [Conditions] Deregistration failed → mark as Failed to prevent stuck state
			model.SetCondition(&subnetInfo.Conditions, model.ConditionReady, model.ConditionFalse, model.ReasonDeregisterFailed, err.Error())
			subnetInfo.Status = model.DeriveStatus(resourceType, subnetInfo.Conditions)
			subnetInfo.SystemMessage = err.Error()
			failVal, marshalErr := json.Marshal(subnetInfo)
			if marshalErr == nil {
				_ = kvstore.Put(subnetKey, string(failVal))
			}
			return emptyRet, err
		}
	}

	// Delete the saved the subnet info
	err = kvstore.Delete(subnetKey)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Update the vNet info
	for i, s := range vNetInfo.SubnetInfoList {
		if s.Id == subnetId {
			vNetInfo.SubnetInfoList = append(vNetInfo.SubnetInfoList[:i], vNetInfo.SubnetInfoList[i+1:]...)
			break
		}
	}
	// [Conditions] Update VNet children status after subnet deregistration
	hasSubnets := len(vNetInfo.SubnetInfoList) > 0
	if hasSubnets {
		model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonAllReady, "")
	} else {
		model.SetCondition(&vNetInfo.Conditions, model.ConditionChildrenReady, model.ConditionTrue, model.ReasonNoChildren, "")
	}
	vNetInfo.Status = model.DeriveStatus(parentResourceType, vNetInfo.Conditions)

	// Save the updated vNet info
	val, err = json.Marshal(vNetInfo)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	err = PutResourceObject(vNetKey, val)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}

	// Store label info using CreateOrUpdateLabel
	// labels := map[string]string{
	// 	model.LabelManager:  model.StrManager,
	// 	"namespace": nsId,
	// }

	err = label.DeleteLabelObject(model.StrSubnet, subnetInfo.Uid)
	if err != nil {
		log.Error().Err(err).Msg("")
		return emptyRet, err
	}
	if subnetInfo.CspResourceName != "" && subnetInfo.CspResourceName != subnetInfo.Uid {
		_ = label.DeleteLabelObject(model.StrSubnet, subnetInfo.CspResourceName)
	}

	// [Output] the message
	ret.Message = fmt.Sprintf("the subnet (%s) has been deregistered", subnetId)
	log.Info().Msgf("Subnet deregistered: id=%s", subnetId)

	return ret, nil
}

/*
 * The following functions are used for Designing VNets
 */

// GetFirstNZones returns the first N zones of the given connection
func GetFirstNZones(connectionName string, firstN int) ([]string, int, error) {

	// TODO: Update the validation logic
	// It's a temporary validation logic due to the connection name pattern

	// Resolve the region detail from the connection's config, not by splitting its name.
	connConfig, err := common.GetConnConfig(connectionName)
	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, 0, err
	}
	regionDetail := connConfig.RegionDetail
	// Check if the region detail exists or not
	if regionDetail.RegionName == "" && len(regionDetail.Zones) == 0 {
		err := fmt.Errorf("invalid region/zone for connection: %s", connectionName)
		log.Error().Err(err).Msg("")
		return nil, 0, err
	}

	// Get the first N zones
	zones := regionDetail.Zones
	length := len(zones)
	if length > firstN {
		zones = zones[:firstN]
		length = firstN
	}

	if len(zones) == 0 {
		return nil, 0, nil
	}

	return zones, length, nil
}

// FindSubnetByZone finds a subnet that matches the specified zone from a VNet.
// If zone is empty or no matching subnet is found, returns the first (default) subnet.
// This is useful for VM placement in a specific zone when the user explicitly specifies one.
//
// Parameters:
//   - nsId: Namespace ID
//   - vNetId: VNet ID to search subnets in
//   - zone: Target zone to find matching subnet (empty string means use default)
//
// Returns:
//   - subnetId: The ID of the matching or default subnet
//   - subnetZone: The actual zone of the selected subnet
//   - error: Error if VNet doesn't exist or has no subnets
func FindSubnetByZone(nsId string, vNetId string, zone string) (subnetId string, subnetZone string, err error) {
	log.Debug().Msgf("FindSubnetByZone: nsId=%s, vNetId=%s, zone=%s", nsId, vNetId, zone)

	// Get VNet info to access subnet list
	vNetInfo, err := GetVNet(nsId, vNetId)
	if err != nil {
		return "", "", apierr.Wrap(err, fmt.Sprintf("failed to get VNet '%s'", vNetId))
	}

	if len(vNetInfo.SubnetInfoList) == 0 {
		return "", "", fmt.Errorf("VNet '%s' has no subnets", vNetId)
	}

	// If zone is specified, try to find a matching subnet
	if zone != "" {
		for _, subnet := range vNetInfo.SubnetInfoList {
			if subnet.Zone == zone {
				log.Info().Msgf("Found subnet '%s' matching zone '%s'", subnet.Id, zone)
				return subnet.Id, subnet.Zone, nil
			}
		}
		log.Warn().Msgf("No subnet found matching zone '%s', using default subnet", zone)
	}

	// Return the first (default) subnet if no zone specified or no match found
	defaultSubnet := vNetInfo.SubnetInfoList[0]
	log.Debug().Msgf("Using default subnet '%s' (zone: '%s')", defaultSubnet.Id, defaultSubnet.Zone)
	return defaultSubnet.Id, defaultSubnet.Zone, nil
}
