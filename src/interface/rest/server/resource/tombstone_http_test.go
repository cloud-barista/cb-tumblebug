package resource

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvtest"
	"github.com/labstack/echo/v4"
)

func setupHTTPMemoryKv(t *testing.T) {
	t.Helper()
	cleanup := kvstore.SetTestStore(kvtest.NewMemoryStore())
	t.Cleanup(cleanup)
}

func TestRestPostVNetTombstoneConflictReturns409(t *testing.T) {
	setupHTTPMemoryKv(t)
	nsId, vNetId := "ns-http-vnet", "vnet-ts"
	connCfg := model.ConnConfig{
		ConfigName:   "aws-test",
		ProviderName: "aws",
		RegionDetail: model.RegionDetail{
			RegionName: "ap-northeast-2",
			Zones:      []string{"ap-northeast-2a"},
		},
	}
	cb, _ := json.Marshal(connCfg)
	_ = kvstore.Put(common.GenConnectionKey("aws-test"), string(cb))
	vNet := model.VNetInfo{
		ResourceType:        model.StrVNet,
		Id:                  vNetId,
		Name:                vNetId,
		ConnectionName:      "aws-test",
		Status:              model.NetworkStatusFailed,
		DeletionRequestedAt: "2026-12-22T02:00:00Z",
	}
	vb, _ := json.Marshal(vNet)
	_ = kvstore.Put(common.GenResourceKey(nsId, model.StrVNet, vNetId), string(vb))

	e := echo.New()
	body := `{"name":"vnet-ts","connectionName":"aws-test","cidrBlock":"10.0.0.0/16","subnetInfoList":[{"name":"sub-1","ipv4_CIDR":"10.0.1.0/24"}]}`
	req := httptest.NewRequest(http.MethodPost, "/tumblebug/ns/"+nsId+"/resources/vNet", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("nsId")
	c.SetParamValues(nsId)

	if err := RestPostVNet(c); err != nil {
		t.Fatalf("RestPostVNet returned error: %v", err)
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestRestPostRegisterVNetTombstoneConflictReturns409(t *testing.T) {
	setupHTTPMemoryKv(t)
	nsId, vNetId := "ns-http-reg", "vnet-ts"
	connCfg := model.ConnConfig{
		ConfigName:   "aws-test",
		ProviderName: "aws",
		RegionDetail: model.RegionDetail{
			RegionName: "ap-northeast-2",
			Zones:      []string{"ap-northeast-2a"},
		},
	}
	cb, _ := json.Marshal(connCfg)
	_ = kvstore.Put(common.GenConnectionKey("aws-test"), string(cb))

	vNet := model.VNetInfo{
		ResourceType:        model.StrVNet,
		Id:                  vNetId,
		Name:                vNetId,
		ConnectionName:      "aws-test",
		Status:              model.NetworkStatusFailed,
		DeletionRequestedAt: "2026-12-22T02:00:00Z",
	}
	vb, _ := json.Marshal(vNet)
	_ = kvstore.Put(common.GenResourceKey(nsId, model.StrVNet, vNetId), string(vb))

	e := echo.New()
	body := `{"name":"vnet-ts","connectionName":"aws-test","cspResourceId":"vpc-123"}`
	req := httptest.NewRequest(http.MethodPost, "/tumblebug/ns/"+nsId+"/registerCspResource/vNet", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("nsId")
	c.SetParamValues(nsId)

	if err := RestPostRegisterVNet(c); err != nil {
		t.Fatalf("RestPostRegisterVNet returned error: %v", err)
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestRestDelSubnetUnconfirmedDeletionReturns409(t *testing.T) {
	setupHTTPMemoryKv(t)
	origURL := model.SpiderRestUrl
	t.Cleanup(func() { model.SpiderRestUrl = origURL })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Result":"false"}`))
	}))
	t.Cleanup(srv.Close)
	model.SpiderRestUrl = srv.URL

	nsId, vNetId, subId := "ns-http-sub", "vnet-1", "sub-1"
	vNet := model.VNetInfo{
		ResourceType:    model.StrVNet,
		Id:              vNetId,
		Name:            vNetId,
		CspResourceName: "sp-vnet-1",
		ConnectionName:  "aws-test",
		Status:          model.NetworkStatusAvailable,
	}
	sub := model.SubnetInfo{
		ResourceType:    model.StrSubnet,
		Id:              subId,
		Name:            subId,
		CspVNetName:     "sp-vnet-1",
		CspResourceName: "sp-sub-1",
		ConnectionName:  "aws-test",
		Status:          model.NetworkStatusAvailable,
	}
	vb, _ := json.Marshal(vNet)
	sb, _ := json.Marshal(sub)
	_ = kvstore.Put(common.GenResourceKey(nsId, model.StrVNet, vNetId), string(vb))
	_ = kvstore.Put(common.GenChildResourceKey(nsId, model.StrSubnet, vNetId, subId), string(sb))

	e := echo.New()
	req := httptest.NewRequest(http.MethodDelete, "/tumblebug/ns/"+nsId+"/resources/vNet/"+vNetId+"/subnet/"+subId, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("nsId", "vNetId", "subnetId")
	c.SetParamValues(nsId, vNetId, subId)

	if err := RestDelSubnet(c); err != nil {
		t.Fatalf("RestDelSubnet returned error: %v", err)
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestRestPostVNetFromTemplateTombstoneConflictReturns409(t *testing.T) {
	setupHTTPMemoryKv(t)
	nsId, tplId, vNetId := "ns-http-vtpl", "tpl-1", "vnet-ts"
	_ = kvstore.Put("/ns/"+nsId, `{"id":"`+nsId+`","name":"`+nsId+`"}`)

	tpl := model.VNetTemplateInfo{
		Id:   tplId,
		Name: tplId,
		VNetReq: &model.VNetReq{
			Name:           "orig",
			ConnectionName: "aws-test",
			CidrBlock:      "10.0.0.0/16",
			SubnetInfoList: []model.SubnetReq{{Name: "sub-1", IPv4_CIDR: "10.0.1.0/24"}},
		},
	}
	tb, _ := json.Marshal(tpl)
	_ = kvstore.Put(common.GenTemplateKey(nsId, model.StrVNet, tplId), string(tb))

	vNet := model.VNetInfo{
		ResourceType:        model.StrVNet,
		Id:                  vNetId,
		Name:                vNetId,
		ConnectionName:      "aws-test",
		Status:              model.NetworkStatusFailed,
		DeletionRequestedAt: "2026-12-22T02:00:00Z",
	}
	vb, _ := json.Marshal(vNet)
	_ = kvstore.Put(common.GenResourceKey(nsId, model.StrVNet, vNetId), string(vb))

	e := echo.New()
	body := `{"name":"vnet-ts"}`
	req := httptest.NewRequest(http.MethodPost, "/tumblebug/ns/"+nsId+"/resources/vNet/template/"+tplId, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("nsId", "templateId")
	c.SetParamValues(nsId, tplId)

	if err := RestPostVNetFromTemplate(c); err != nil {
		t.Fatalf("RestPostVNetFromTemplate returned error: %v", err)
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestRestPostSecurityGroupFromTemplateTombstoneConflictReturns409(t *testing.T) {
	setupHTTPMemoryKv(t)
	nsId, tplId, sgId := "ns-http-sgtpl", "tpl-sg-1", "sg-ts"
	_ = kvstore.Put("/ns/"+nsId, `{"id":"`+nsId+`","name":"`+nsId+`"}`)

	rules := []model.FirewallRuleReq{
		{Ports: "22", Protocol: "TCP", Direction: "inbound", CIDR: "0.0.0.0/0"},
	}
	tpl := model.SecurityGroupTemplateInfo{
		Id:   tplId,
		Name: tplId,
		SecurityGroupReq: model.SecurityGroupReq{
			Name:           "orig-sg",
			ConnectionName: "aws-test",
			VNetId:         "vnet-1",
			FirewallRules:  &rules,
		},
	}
	tb, _ := json.Marshal(tpl)
	_ = kvstore.Put(common.GenTemplateKey(nsId, model.StrSecurityGroup, tplId), string(tb))

	sg := model.SecurityGroupInfo{
		ResourceType:        model.StrSecurityGroup,
		Id:                  sgId,
		Name:                sgId,
		ConnectionName:      "aws-test",
		VNetId:              "vnet-1",
		Status:              model.ResourceStatusFailed,
		DeletionRequestedAt: "2026-12-22T02:00:00Z",
	}
	sb, _ := json.Marshal(sg)
	_ = kvstore.Put(common.GenResourceKey(nsId, model.StrSecurityGroup, sgId), string(sb))

	e := echo.New()
	body := `{"name":"sg-ts"}`
	req := httptest.NewRequest(http.MethodPost, "/tumblebug/ns/"+nsId+"/resources/securityGroup/template/"+tplId, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("nsId", "templateId")
	c.SetParamValues(nsId, tplId)

	if err := RestPostSecurityGroupFromTemplate(c); err != nil {
		t.Fatalf("RestPostSecurityGroupFromTemplate returned error: %v", err)
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
}
