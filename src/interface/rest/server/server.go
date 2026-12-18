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

// Package server is to handle REST API
package server

import (
	"context"
	"errors"

	// "log"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/common/logfilter"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"

	"github.com/rs/zerolog/log"

	"github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/auth"

	rest_common "github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/common"
	rest_label "github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/common/label"
	rest_infra "github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/infra"
	"github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/middlewares"
	"github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/middlewares/authmw"
	rest_resource "github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/resource"
	rest_netutil "github.com/cloud-barista/cb-tumblebug/src/interface/rest/server/util"

	"crypto/subtle"
	"fmt"
	"os"

	"net/http"

	// REST API (echo)
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"

	// echo-swagger middleware
	_ "github.com/cloud-barista/cb-tumblebug/src/interface/rest/docs"
	echoSwagger "github.com/swaggo/echo-swagger"
)

//var masterConfigInfos confighandler.MASTERCONFIGTYPE

const (
	infoColor    = "\033[1;34m%s\033[0m"
	titleColor   = "\033[1;34m"
	noticeColor  = "\033[1;36m%s\033[0m"
	warningColor = "\033[1;33m"
	errorColor   = "\033[1;31m%s\033[0m"
	debugColor   = "\033[0;36m%s\033[0m"
	resetColor   = "\033[0m" // Reset color
)

const (
	website = " https://github.com/cloud-barista/cb-tumblebug"
	banner  = `

  ██████╗██████╗    ████████╗██████╗      
 ██╔════╝██╔══██╗   ╚══██╔══╝██╔══██╗     
 ██║     ██████╔╝█████╗██║   ██████╔╝     
 ██║     ██╔══██╗╚════╝██║   ██╔══██╗     
 ╚██████╗██████╔╝      ██║   ██████╔╝     
  ╚═════╝╚═════╝       ╚═╝   ╚═════╝      

 Multi-cloud infrastructure management
 _____________________________________`
)

// Helper function to check if request should skip logging/tracking
func shouldSkipRequestLog(c echo.Context) bool {
	path := c.Request().URL.Path
	method := c.Request().Method
	queryString := c.QueryString()

	// Build URL with proper separator
	url := path
	if queryString != "" {
		url = path + "?" + queryString
	}

	// Skip OPTIONS method requests
	if method == "OPTIONS" {
		return true
	}

	return logfilter.ShouldSkip(logfilter.RequestSkipPatterns, method, url)
}

// RunServer func start Rest API server
func RunServer() {

	log.Info().Msg("REST API Server is starting")

	e := echo.New()

	// Middleware

	e.Use(middlewares.Zerologger(logfilter.APISkipPatterns))
	e.Use(middlewares.SlowRequestLogger(logfilter.APISkipPatterns, 2*time.Second))

	e.Use(middleware.Recover())
	e.Use(middlewares.RemoveMultipartTempFiles)
	// Ahead of the request tracker, which reads the whole body into memory
	e.Use(middlewares.LimitMultipartBody(rest_infra.TransferFileSizeLimit+1<<20, "/transferFile"))
	// "*" (forward) and objectKey go on to CB-Spider as the client encoded them; the image handlers decode imageId themselves
	e.Use(middlewares.DecodePathParams("*", "objectKey", "imageId"))
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level: 5,
		Skipper: func(c echo.Context) bool {
			if strings.EqualFold(c.Request().Header.Get("Upgrade"), "websocket") {
				return true
			}
			p := c.Request().URL.Path
			return strings.Contains(p, "/stream/") || strings.HasPrefix(p, "/tumblebug/ws/")
		},
	}))
	// Global ceiling per client IP (TB_API_RATE_LIMIT_GLOBAL="rate:burst", default 200:400).
	e.Use(rateLimiterFromEnv("TB_API_RATE_LIMIT_GLOBAL", 200, 400))

	// Custom middleware for RequestContext
	// Injects request-scoped metadata (credential holder, request ID, etc.)
	// into context.Context so core functions can access them without parameter drilling.
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := c.Request().Context()

			// Credential holder
			holder := c.Request().Header.Get(model.CredentialHolderHeaderKey)
			if holder == "" {
				holder = model.DefaultCredentialHolder
			}
			holder = strings.ToLower(holder)
			// Validate holder name (reject hyphens and other invalid characters)
			if err := common.ValidateCredentialHolderName(holder); err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{
					"message": fmt.Sprintf("Invalid X-Credential-Holder header: %s", err.Error()),
				})
			}
			ctx = common.WithCredentialHolder(ctx, holder)

			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	})

	// Custom middleware for RequestID and RequestDetails
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if shouldSkipRequestLog(c) {
				// Proxies (e.g., Envoy gateway) inject X-Request-ID; drop it on
				// tracking-skipped endpoints so they follow the untracked path.
				c.Request().Header.Del(echo.HeaderXRequestID)
				return next(c)
			}
			return middlewares.RequestIdAndDetailsIssuer(next)(c)
		}
	})

	// Custom middleware for tracing
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if shouldSkipRequestLog(c) {
				return next(c)
			}
			return middlewares.TracingMiddleware(next)(c)
		}
	})

	// Custom middleware for ResponseBodyDump
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if shouldSkipRequestLog(c) {
				return next(c)
			}
			return middlewares.ResponseBodyDump()(next)(c)
		}
	})

	e.HideBanner = true
	//e.colorer.Printf(banner, e.colorer.Red("v"+Version), e.colorer.Blue(website))

	// Route for system management
	// The spec declares a relative server URL, so the API base follows whatever
	// origin the doc was served from (direct port or gateway).
	swaggerRedirect := func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/tumblebug/api/index.html")
	}
	e.GET("/tumblebug/api", swaggerRedirect)
	e.GET("/tumblebug/api/", swaggerRedirect)
	e.GET("/tumblebug/api/*", echoSwagger.WrapHandler)

	e.GET("/tumblebug/livez", rest_common.RestGetLivez)
	e.GET("/tumblebug/readyz", rest_common.RestGetReadyz)
	e.PUT("/tumblebug/readyz/init", rest_common.RestSetSystemInitialized)
	e.DELETE("/tumblebug/readyz/init", rest_common.RestUnsetSystemInitialized)
	e.GET("/tumblebug/httpVersion", rest_common.RestCheckHTTPVersion)
	e.POST("/tumblebug/testStreamResponse", rest_common.RestTestStreamResponse)

	// Notifier (ntfy) management
	e.GET("/tumblebug/notifier", rest_common.RestGetNotifier)
	e.PUT("/tumblebug/notifier", rest_common.RestPutNotifier)
	e.DELETE("/tumblebug/notifier", rest_common.RestDeleteNotifier)
	e.POST("/tumblebug/notifier/ntfy", rest_common.RestPostNotifierNtfy)
	e.POST("/tumblebug/notifier/test", rest_common.RestPostNotifierTest)
	e.POST("/tumblebug/notifier/publish", rest_common.RestPostNotifierPublish)
	e.GET("/tumblebug/notifier/messages", rest_common.RestGetNotifierMessages)
	e.POST("/tumblebug/notifier/reader", rest_common.RestPostNotifierReader)
	e.GET("/tumblebug/notifier/reader", rest_common.RestGetNotifierReaders)
	e.DELETE("/tumblebug/notifier/reader/:name", rest_common.RestDeleteNotifierReader)

	// Observability (OTel endpoint + Grafana that Nodes send metrics and logs to)
	e.GET("/tumblebug/observability", rest_common.RestGetObservability)
	e.PUT("/tumblebug/observability", rest_common.RestPutObservability)
	e.DELETE("/tumblebug/observability", rest_common.RestDeleteObservability)
	e.POST("/tumblebug/observability/stack", rest_common.RestPostObservabilityStack)
	e.POST("/tumblebug/observability/test", rest_common.RestPostObservabilityTest)
	e.POST("/tumblebug/observability/reader", rest_common.RestPostObservabilityReader)
	e.GET("/tumblebug/observability/reader", rest_common.RestGetObservabilityReaders)
	e.DELETE("/tumblebug/observability/reader/:name", rest_common.RestDeleteObservabilityReader)

	allowedOrigins := os.Getenv("TB_ALLOW_ORIGINS")
	if allowedOrigins == "" {
		log.Fatal().Msg("TB_ALLOW_ORIGINS env variable for CORS is " + allowedOrigins +
			". Please provide a proper value and source setup.env again. EXITING...")
		// allowedOrigins = "*"
	}
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{allowedOrigins},
		AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
	}))

	// Conditions to prevent abnormal operation due to typos (e.g., ture, falss, etc.)
	authEnabled := os.Getenv("TB_AUTH_ENABLED") == "true"
	authMode := os.Getenv("TB_AUTH_MODE")

	apiUser := os.Getenv("TB_API_USERNAME")
	apiPass := os.Getenv("TB_API_PASSWORD")

	trApiUser := os.Getenv("TB_TERRARIUM_API_USERNAME")
	trApiPass := os.Getenv("TB_TERRARIUM_API_PASSWORD")

	// Setup Middlewares for auth
	var basicAuthMw echo.MiddlewareFunc
	var jwtAuthMw echo.MiddlewareFunc

	if authEnabled {
		switch authMode {
		case "basic":
			log.Debug().Msg("Auth mode: Basic")
			// Setup Basic Auth Middleware
			basicAuthMw = middleware.BasicAuthWithConfig(middleware.BasicAuthConfig{
				Skipper: func(c echo.Context) bool {
					if c.Path() == "/tumblebug/livez" ||
						c.Path() == "/tumblebug/readyz" ||
						c.Path() == "/tumblebug/readyz/init" ||
						c.Path() == "/tumblebug/httpVersion" ||
						c.Path() == "/tumblebug/ws/terminal" {
						return true
					}

					// Skip Object Storage APIs that use AWS4-HMAC-SHA256 authentication
					path := c.Path()
					if strings.HasPrefix(path, "/tumblebug/resources/objectStorage") {
						// Check if Authorization header contains AWS4-HMAC-SHA256
						authHeader := c.Request().Header.Get("Authorization")
						if strings.HasPrefix(authHeader, "AWS4-HMAC-SHA256") {
							return true // Skip Basic Auth for AWS4-HMAC-SHA256
						}
					}
					return false
				},
				Validator: func(username, password string, c echo.Context) (bool, error) {
					// Use constant time comparison to prevent timing attacks
					if subtle.ConstantTimeCompare([]byte(username), []byte(apiUser)) == 1 &&
						subtle.ConstantTimeCompare([]byte(password), []byte(apiPass)) == 1 {
						return true, nil
					}
					return false, nil
				},
			})
			log.Info().Msg("Basic Auth Middleware is initialized successfully")
		case "jwt":
			log.Debug().Msg("Auth mode: JWT")
			// Setup JWT Auth Middleware
			err := authmw.InitJwtAuthMw(os.Getenv("TB_IAM_MANAGER_REST_URL"), "/api/auth/certs")
			if err != nil {
				log.Fatal().Err(err).Msg("Failed to initialize JWT Auth Middleware")
			} else {
				authSkipPatterns := [][]string{
					{"/tumblebug/livez"},
					{"/tumblebug/readyz"},
					{"/tumblebug/readyz/init"},
					{"/tumblebug/httpVersion"},
					{"/tumblebug/ws/terminal"},
				}
				jwtAuthMw = authmw.JwtAuthMw(authSkipPatterns)
				log.Info().Msg("JWT Auth Middleware is initialized successfully")
			}
		default:
			log.Fatal().Msg("TB_AUTH_MODE is not set properly. Please set it to 'basic' or 'jwt'. EXITING...")
		}
	}

	// Set basic auth middleware for root group
	if authEnabled && authMode == "basic" && basicAuthMw != nil {
		log.Debug().Msg("Setting up Basic Auth Middleware for root group")
		e.Use(basicAuthMw)
	}

	// [Temp - start] For JWT auth test, a route group and an API
	authGroup := e.Group("/tumblebug/auth")
	if authEnabled && authMode == "jwt" && jwtAuthMw != nil {
		log.Debug().Msg("Setting up JWT Auth Middleware for /tumblebug/auth group")
		authGroup.Use(jwtAuthMw)
	}
	authGroup.GET("/test", auth.TestJWTAuth)
	// [Temp - end] For JWT auth test, a route group and an API

	fmt.Print(banner)
	fmt.Println("\n ")
	fmt.Printf(infoColor, website)
	fmt.Println("\n \n ")

	// Route

	e.GET("/tumblebug/checkNs/:nsId", rest_common.RestCheckNs)

	e.GET("/tumblebug/cloudInfo", rest_common.RestGetCloudInfo)
	// Register a CSP that did not exist when the server started (ex: an OpenStack
	// CB-Tumblebug just deployed onto a VM it created).
	e.POST("/tumblebug/cloudInfo/:providerName", rest_common.RestRegisterCspDefinition)
	e.DELETE("/tumblebug/cloudInfo/:providerName", rest_common.RestUnregisterCspDefinition)
	e.GET("/tumblebug/connConfig", rest_common.RestGetConnConfigList)
	e.GET("/tumblebug/connConfig/:connConfigName", rest_common.RestGetConnConfig)
	e.GET("/tumblebug/provider", rest_common.RestGetProviderList)
	e.GET("/tumblebug/provider/:providerName/region", rest_common.RestGetRegions)
	e.GET("/tumblebug/provider/:providerName/region/:regionName", rest_common.RestGetRegion)
	e.GET("/tumblebug/regionFromCsp", rest_common.RestGetRegionListFromCsp)
	e.GET("/tumblebug/k8sClusterInfo", rest_common.RestGetK8sClusterInfo)
	e.GET("/tumblebug/k8sStorageInfo", rest_common.RestGetK8sStorageInfo)

	e.GET("/tumblebug/credential/publicKey", rest_common.RestGetPublicKeyForCredentialEncryption)
	e.GET("/tumblebug/credential/openbaoStatus", rest_common.RestGetOpenBaoStatus)
	e.POST("/tumblebug/credential", rest_common.RestRegisterCredential)
	e.GET("/tumblebug/credentialHolder", rest_common.RestGetCredentialHolderList)
	e.GET("/tumblebug/credentialHolder/:holderId", rest_common.RestGetCredentialHolder)

	e.POST("/tumblebug/lookupSpecs", rest_resource.RestLookupSpecList)
	e.POST("/tumblebug/lookupSpec", rest_resource.RestLookupSpec)

	e.POST("/tumblebug/lookupImages", rest_resource.RestLookupImageList)
	e.POST("/tumblebug/lookupImage", rest_resource.RestLookupImage)

	e.POST("/tumblebug/inspectResources", rest_common.RestInspectResources)
	e.POST("/tumblebug/auditCspResources", rest_infra.RestPostAuditCspResources)
	e.GET("/tumblebug/inspectResourcesOverview", rest_common.RestInspectResourcesOverview)
	e.GET("/tumblebug/assetsSummary", rest_common.RestGetAssetsSummary)

	e.POST("/tumblebug/registerCspResources", rest_common.RestRegisterCspNativeResources)
	e.POST("/tumblebug/registerCspResourcesAll", rest_common.RestRegisterCspNativeResourcesAll)

	// Scheduled jobs for CSP resource registration
	e.POST("/tumblebug/registerCspResources/schedule", rest_infra.RestPostScheduleRegisterCspResources)
	e.GET("/tumblebug/registerCspResources/schedule", rest_infra.RestGetScheduleRegisterCspResourcesList)
	e.GET("/tumblebug/registerCspResources/schedule/:jobId", rest_infra.RestGetScheduleRegisterCspResourcesStatus)
	e.PUT("/tumblebug/registerCspResources/schedule/:jobId", rest_infra.RestPutScheduleRegisterCspResources)
	e.PUT("/tumblebug/registerCspResources/schedule/:jobId/pause", rest_infra.RestPutScheduleRegisterCspResourcesPause)
	e.PUT("/tumblebug/registerCspResources/schedule/:jobId/resume", rest_infra.RestPutScheduleRegisterCspResourcesResume)
	e.DELETE("/tumblebug/registerCspResources/schedule/:jobId", rest_infra.RestDeleteScheduleRegisterCspResources)
	e.DELETE("/tumblebug/registerCspResources/schedule", rest_infra.RestDeleteScheduleRegisterCspResourcesAll)

	// @Tags [Admin] System Configuration
	e.POST("/tumblebug/config", rest_common.RestPostConfig)
	e.GET("/tumblebug/config/:configId", rest_common.RestGetConfig)
	e.GET("/tumblebug/config", rest_common.RestGetAllConfig)
	e.DELETE("/tumblebug/config/:configId", rest_common.RestInitConfig)
	e.DELETE("/tumblebug/config", rest_common.RestInitAllConfig)

	e.GET("/tumblebug/request/:reqId", rest_common.RestGetRequest)
	e.GET("/tumblebug/requests", rest_common.RestGetAllRequests)
	e.DELETE("/tumblebug/request/:reqId", rest_common.RestDeleteRequest)
	e.DELETE("/tumblebug/requests", rest_common.RestDeleteAllRequests)

	e.GET("/tumblebug/object", rest_common.RestGetObject)
	e.GET("/tumblebug/objects", rest_common.RestGetObjects)
	e.DELETE("/tumblebug/object", rest_common.RestDeleteObject)
	e.DELETE("/tumblebug/objects", rest_common.RestDeleteObjects)

	e.GET("/tumblebug/loadAssets", rest_resource.RestLoadAssets)
	e.GET("/tumblebug/loadAssetsStatus", rest_resource.RestGetLoadAssetsStatus)
	e.POST("/tumblebug/ns/:nsId/sharedResource", rest_resource.RestCreateSharedResource)
	e.DELETE("/tumblebug/ns/:nsId/sharedResources", rest_resource.RestDelAllSharedResources)
	e.POST("/tumblebug/ns/:nsId/sharedResources/recoverDependencies", rest_resource.RestRegisterSharedResourceDependencies)

	e.POST("/tumblebug/forward/*", rest_common.RestForwardAnyReqToAny)

	// Utility for network design
	e.POST("/tumblebug/util/net/design", rest_netutil.RestPostUtilToDesignNetwork)
	e.POST("/tumblebug/util/net/validate", rest_netutil.RestPostUtilToValidateNetwork)
	e.POST("/tumblebug/util/vNet/design", rest_netutil.RestPostUtilToDesignVNet)

	// Route for NameSpace nodegroup
	g := e.Group("/tumblebug/ns", common.NsValidation())

	//Namespace Management
	g.POST("", rest_common.RestPostNs)
	g.GET("/:nsId", rest_common.RestGetNs)
	g.GET("", rest_common.RestGetAllNs)
	g.PUT("/:nsId", rest_common.RestPutNs)
	g.DELETE("/:nsId", rest_common.RestDelNs)
	g.DELETE("", rest_common.RestDelAllNs)

	// Resource Label
	e.PUT("/tumblebug/label/:labelType/:uid", rest_label.RestCreateOrUpdateLabel)
	e.PUT("/tumblebug/mergeCSPLabel/:labelType/:uid", rest_label.RestMergeCSPResourceLabel)
	e.DELETE("/tumblebug/label/:labelType/:uid/:key", rest_label.RestRemoveLabel)
	e.GET("/tumblebug/label/:labelType/:uid", rest_label.RestGetLabels)
	e.GET("/tumblebug/resources/:labelType", rest_label.RestGetResourcesByLabelSelector)
	e.GET("/tumblebug/labelInfo", rest_label.RestGetSystemLabelInfo)

	//Infra Management
	g.POST("/:nsId/infra", rest_infra.RestPostInfra)
	g.POST("/:nsId/registerCspNode", rest_infra.RestPostRegisterCSPNativeNode)

	e.POST("/tumblebug/recommendSpec", rest_infra.RestRecommendSpec)
	e.GET("/tumblebug/recommendSpecOptions", rest_infra.RestRecommendSpecOptions)
	e.POST("/tumblebug/recommendAlternativeNodeConfig", rest_infra.RestRecommendAlternativeNodeConfig)
	e.POST("/tumblebug/infraDynamicCheckRequest", rest_infra.RestPostInfraDynamicCheckRequest)
	e.POST("/tumblebug/specImagePairReview", rest_infra.RestPostSpecImagePairReview)
	e.POST("/tumblebug/systemInfra", rest_infra.RestPostSystemInfra)

	g.POST("/:nsId/infraDynamic", rest_infra.RestPostInfraDynamic)
	g.POST("/:nsId/infraDynamicReview", rest_infra.RestPostInfraDynamicReview)
	g.POST("/:nsId/infraAutopilot", rest_infra.RestPostInfraAutopilot)
	g.POST("/:nsId/infraAutopilotReview", rest_infra.RestPostInfraAutopilotReview)
	g.GET("/:nsId/infraAutopilot/:infraId/status", rest_infra.RestGetInfraAutopilotStatus)
	g.POST("/:nsId/infra/:infraId/retryFailedNodesReview", rest_infra.RestPostRetryFailedNodesReview)
	g.POST("/:nsId/infra/:infraId/retryFailedNodes", rest_infra.RestPostRetryFailedNodes)

	g.POST("/:nsId/infra/:infraId/nodeGroupDynamic", rest_infra.RestPostInfraNodeGroupDynamic)
	g.PUT("/:nsId/infra/:infraId/nodeGroupDynamic/:nodeGroupId", rest_infra.RestPutInfraNodeGroupDynamic)
	g.POST("/:nsId/infra/:infraId/nodeGroupDynamicReview", rest_infra.RestPostInfraDynamicNodeGroupNodeReview)

	// Template-based Infra provisioning
	g.POST("/:nsId/infra/template/:templateId", rest_infra.RestPostInfraDynamicFromTemplate)

	// Infra Dynamic Template Management
	g.POST("/:nsId/template/infra", rest_infra.RestPostInfraDynamicTemplate)
	g.GET("/:nsId/template/infra", rest_infra.RestGetAllInfraDynamicTemplate)
	g.GET("/:nsId/template/infra/:templateId", rest_infra.RestGetInfraDynamicTemplate)
	g.PUT("/:nsId/template/infra/:templateId", rest_infra.RestPutInfraDynamicTemplate)
	g.DELETE("/:nsId/template/infra/:templateId", rest_infra.RestDeleteInfraDynamicTemplate)
	g.DELETE("/:nsId/template/infra", rest_infra.RestDeleteAllInfraDynamicTemplate)

	// Init script templates (first-boot scripts referenced from initScript of Infra/NodeGroup requests)
	g.POST("/:nsId/template/initScript", rest_infra.RestPostInitScriptTemplate)
	g.GET("/:nsId/template/initScript", rest_infra.RestGetAllInitScriptTemplate)
	g.GET("/:nsId/template/initScript/:templateId", rest_infra.RestGetInitScriptTemplate)
	g.PUT("/:nsId/template/initScript/:templateId", rest_infra.RestPutInitScriptTemplate)
	g.DELETE("/:nsId/template/initScript/:templateId", rest_infra.RestDeleteInitScriptTemplate)
	g.DELETE("/:nsId/template/initScript", rest_infra.RestDeleteAllInitScriptTemplate)

	// Provisioning History and Analytics Routes
	e.GET("/tumblebug/provisioning/log/:specId", rest_infra.RestGetProvisioningLog)
	e.DELETE("/tumblebug/provisioning/log/:specId", rest_infra.RestDeleteProvisioningLog)
	e.GET("/tumblebug/provisioning/risk/:specId", rest_infra.RestAnalyzeProvisioningRisk)
	e.GET("/tumblebug/provisioning/risk/detailed", rest_infra.RestAnalyzeProvisioningRiskDetailed)
	e.POST("/tumblebug/provisioning/event", rest_infra.RestRecordProvisioningEvent)

	g.GET("/:nsId/infra/:infraId/initScript", rest_infra.RestGetInfraInitScript)
	g.GET("/:nsId/infra/:infraId/associatedResources", rest_infra.RestGetInfraAssociatedResources)
	g.PUT("/:nsId/infra/:infraId/associatedSecurityGroups", rest_infra.RestPutInfraAssociatedSecurityGroups)

	g.GET("/:nsId/infra/:infraId/configCopy", rest_infra.RestGetInfraReqFromInfra)

	//g.GET("/:nsId/infra/:infraId", rest_infra.RestGetInfra, middleware.TimeoutWithConfig(middleware.TimeoutConfig{Timeout: 20 * time.Second}), middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(1)))
	//g.GET("/:nsId/infra", rest_infra.RestGetAllInfra, middleware.TimeoutWithConfig(middleware.TimeoutConfig{Timeout: 20 * time.Second}), middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(1)))
	// path specific timeout and ratelimit
	// timeout middleware
	timeoutConfig := middleware.TimeoutConfig{
		Timeout:      120 * time.Second,
		Skipper:      middleware.DefaultSkipper,
		ErrorMessage: "Error: request time out (120s)",
	}

	// The two heaviest reads keep their own ceilings (TB_API_RATE_LIMIT_INFRA_GET / _INFRA_LIST,
	// "rate:burst"); identical requests within a second are served from the read cache.
	g.GET("/:nsId/infra/:infraId", rest_infra.RestGetInfra, middleware.TimeoutWithConfig(timeoutConfig),
		rateLimiterFromEnv("TB_API_RATE_LIMIT_INFRA_GET", 5, 15))
	g.GET("/:nsId/infra", rest_infra.RestGetAllInfra, middleware.TimeoutWithConfig(timeoutConfig),
		rateLimiterFromEnv("TB_API_RATE_LIMIT_INFRA_LIST", 10, 30))

	// g.PUT("/:nsId/infra/:infraId", rest_infra.RestPutInfra)
	g.DELETE("/:nsId/infra/:infraId", rest_infra.RestDelInfra)
	g.DELETE("/:nsId/infra", rest_infra.RestDelAllInfra)

	g.POST("/:nsId/infra/:infraId/node", rest_infra.RestPostInfraNode)
	g.GET("/:nsId/infra/:infraId/node/:nodeId", rest_infra.RestGetInfraNode)
	g.GET("/:nsId/infra/:infraId/nodegroup", rest_infra.RestGetInfraGroupIds)
	g.GET("/:nsId/infra/:infraId/nodegroup/:nodegroupId", rest_infra.RestGetInfraGroupNodes)
	g.GET("/:nsId/infra/:infraId/cluster", rest_infra.RestGetInfraClusters)
	g.GET("/:nsId/infra/:infraId/cluster/:clusterId", rest_infra.RestGetInfraCluster)
	g.POST("/:nsId/infra/:infraId/nodegroup/:nodegroupId", rest_infra.RestPostInfraNodeGroupScaleOut)

	//g.GET("/:nsId/infra/:infraId/node", rest_infra.RestGetAllInfraNode)
	// g.PUT("/:nsId/infra/:infraId/node/:nodeId", rest_infra.RestPutInfraNode)
	g.DELETE("/:nsId/infra/:infraId/node/:nodeId", rest_infra.RestDelInfraNode)
	g.DELETE("/:nsId/deregisterResource/infra/:infraId/node/:nodeId", rest_infra.RestDeregisterInfraNode)
	//g.DELETE("/:nsId/infra/:infraId/node", rest_infra.RestDelAllInfraNode)

	//g.POST("/:nsId/infra/recommend", rest_infra.RestPostInfraRecommend)

	g.GET("/:nsId/control/infra/:infraId", rest_infra.RestGetControlInfra)
	g.POST("/:nsId/infra/:infraId/audit", rest_infra.RestPostInfraAudit)
	g.GET("/:nsId/control/infra/:infraId/node/:nodeId", rest_infra.RestGetControlInfraNode)

	g.POST("/:nsId/cmd/infra/:infraId", rest_infra.RestPostCmdInfra)
	g.POST("/:nsId/transferFile/infra/:infraId", rest_infra.RestPostFileToInfra)
	g.POST("/:nsId/transferFileAndCmd/infra/:infraId", rest_infra.RestPostFileAndCmdToInfra)
	g.POST("/:nsId/downloadFile/infra/:infraId/node/:nodeId", rest_infra.RestPostDownloadFileFromInfraNode)

	// SSE stream for real-time command execution log streaming
	g.GET("/:nsId/stream/cmd/infra/:infraId", rest_infra.RestGetCmdInfraStream)

	// Interactive SSH WebSocket terminal (ticket issued via authenticated POST, consumed once on WS upgrade)
	g.POST("/:nsId/infra/:infraId/node/:nodeId/terminal/ticket", rest_infra.RestPostNodeTerminalTicket)
	e.GET("/tumblebug/ws/terminal", rest_infra.RestGetNodeTerminalWs)

	// Command Status Management for Nodes
	g.GET("/:nsId/infra/:infraId/node/:nodeId/commandStatus/:index", rest_infra.RestGetNodeCommandStatus)
	g.GET("/:nsId/infra/:infraId/node/:nodeId/commandStatus", rest_infra.RestListNodeCommandStatus)
	g.DELETE("/:nsId/infra/:infraId/node/:nodeId/commandStatus/:index", rest_infra.RestDeleteNodeCommandStatus)
	g.DELETE("/:nsId/infra/:infraId/node/:nodeId/commandStatus", rest_infra.RestDeleteNodeCommandStatusByCriteria)
	g.DELETE("/:nsId/infra/:infraId/node/:nodeId/commandStatusAll", rest_infra.RestClearAllNodeCommandStatus)

	// Handling Command Count for monitoring (optimized for frequent polling)
	g.GET("/:nsId/infra/:infraId/node/:nodeId/handlingCount", rest_infra.RestGetNodeHandlingCommandCount)
	g.GET("/:nsId/infra/:infraId/handlingCount", rest_infra.RestGetInfraHandlingCommandCount)

	// SSH Host Key Management (TOFU - Trust On First Use)
	g.GET("/:nsId/infra/:infraId/node/:nodeId/sshHostKey", rest_infra.RestGetNodeSshHostKey)
	g.DELETE("/:nsId/infra/:infraId/node/:nodeId/sshHostKey", rest_infra.RestDeleteNodeSshHostKey)

	// New resource-centric SSH command endpoint (replaces POST /:nsId/cmd/infra/:infraId)
	// Note: Keeping original path for backward compatibility, this is an alias
	// g.POST("/:nsId/infra/:infraId/cmd", rest_infra.RestPostCmdInfra)

	// Execution Task Management - follows existing cmd path pattern
	g.GET("/:nsId/cmd/infra/:infraId/task", rest_infra.RestGetInfraExecutionTasks)
	g.GET("/:nsId/cmd/infra/:infraId/task/:taskId", rest_infra.RestGetExecutionTask)
	g.POST("/:nsId/cmd/infra/:infraId/task/:taskId/cancel", rest_infra.RestCancelExecutionTask)

	g.PUT("/:nsId/infra/:infraId/node/:targetNodeId/bastion/:bastionNodeId", rest_infra.RestSetBastionNodes)
	g.PUT("/:nsId/infra/:infraId/node/:targetNodeId/bastion/:bastionInfraId/:bastionNodeId", rest_infra.RestSetBastionNodesWithInfra)
	g.PUT("/:nsId/infra/:infraId/node/:targetNodeId/bastion/:bastionNsId/:bastionInfraId/:bastionNodeId", rest_infra.RestSetBastionNodesWithNs)
	g.DELETE("/:nsId/infra/:infraId/bastion/:bastionNodeId", rest_infra.RestRemoveBastionNodes)
	g.DELETE("/:nsId/infra/:infraId/bastion/:bastionInfraId/:bastionNodeId", rest_infra.RestRemoveBastionNodesWithInfra)
	g.DELETE("/:nsId/infra/:infraId/bastion/:bastionNsId/:bastionInfraId/:bastionNodeId", rest_infra.RestRemoveBastionNodesWithNs)
	g.GET("/:nsId/infra/:infraId/node/:targetNodeId/bastion", rest_infra.RestGetBastionNodes)

	g.POST("/:nsId/installBenchmarkAgent/infra/:infraId", rest_infra.RestPostInstallBenchmarkAgentToInfra)
	g.POST("/:nsId/benchmark/infra/:infraId", rest_infra.RestGetBenchmark)
	g.POST("/:nsId/benchmarkAll/infra/:infraId", rest_infra.RestGetAllBenchmark)
	g.GET("/:nsId/benchmarkLatency/infra/:infraId", rest_infra.RestGetBenchmarkLatency)

	// VPN Sites info
	g.GET("/:nsId/infra/:infraId/site", rest_resource.RestGetSitesInInfra)

	// Site-to-stie VPN management
	// Route for stream response nodegroup
	// streamResponseGroup := e.Group("/tumblebug/stream-response/ns", common.NsValidation())
	g.GET("/:nsId/infra/:infraId/vpn", rest_resource.RestGetAllSiteToSiteVpn)
	vpnGroup := g.Group("/:nsId/infra/:infraId/vpn")
	terrariumURL := model.TerrariumRestUrl + "/readyz"
	vpnGroup.Use(middlewares.CheckReadiness(terrariumURL, trApiUser, trApiPass))
	vpnGroup.POST("", rest_resource.RestPostSiteToSiteVpn)
	vpnGroup.GET("/:vpnId", rest_resource.RestGetSiteToSiteVpn)
	// g.PUT("/:vpnId", rest_resource.RestPutSiteToSiteVpn)
	vpnGroup.DELETE("/:vpnId", rest_resource.RestDeleteSiteToSiteVpn)
	vpnGroup.GET("/:vpnId/request/:requestId", rest_resource.RestGetRequestStatusOfSiteToSiteVpn)
	vpnGroup.POST("/:vpnId/health", rest_infra.RestPostVpnHealthCheck)
	// TBD
	// g.POST("/:nsId/infra/:infraId/vpn/:vpnId", rest_infra.RestPostVpnGcpToAws)
	// g.PUT("/:nsId/infra/:infraId/vpn/:vpnId", rest_infra.RestPutVpnGcpToAws)
	// g.DELETE("/:nsId/infra/:infraId/vpn/:vpnId", rest_infra.RestDeleteVpnGcpToAws)

	//Infra AUTO Policy
	g.POST("/:nsId/policy/infra/:infraId", rest_infra.RestPostInfraPolicy)
	g.GET("/:nsId/policy/infra/:infraId", rest_infra.RestGetInfraPolicy)
	g.GET("/:nsId/policy/infra", rest_infra.RestGetAllInfraPolicy)
	g.PUT("/:nsId/policy/infra/:infraId", rest_infra.RestPutInfraPolicy)
	g.DELETE("/:nsId/policy/infra/:infraId", rest_infra.RestDelInfraPolicy)
	g.DELETE("/:nsId/policy/infra", rest_infra.RestDelAllInfraPolicy)

	// K8sCluster
	e.GET("/tumblebug/availableK8sVersion", rest_resource.RestGetAvailableK8sVersion)
	e.GET("/tumblebug/availableK8sNodeImage", rest_resource.RestGetAvailableK8sNodeImage)
	e.GET("/tumblebug/checkK8sNodeGroupsOnK8sCreation", rest_resource.RestCheckK8sNodeGroupsOnK8sCreation)
	e.GET("/tumblebug/checkK8sNodeImageDesignation", rest_resource.RestCheckK8sNodeImageDesignation)
	e.GET("/tumblebug/requiredK8sSubnetCount", rest_resource.RestGetRequiredK8sSubnetCount)
	g.POST("/:nsId/k8sCluster", rest_resource.RestPostK8sCluster)
	g.POST("/:nsId/k8sCluster/:k8sClusterId/k8sNodeGroup", rest_resource.RestPostK8sNodeGroup)
	g.DELETE("/:nsId/k8sCluster/:k8sClusterId/k8sNodeGroup/:k8sNodeGroupName", rest_resource.RestDeleteK8sNodeGroup)
	g.PUT("/:nsId/k8sCluster/:k8sClusterId/k8sNodeGroup/:k8sNodeGroupName/onAutoscaling", rest_resource.RestPutSetK8sNodeGroupAutoscaling)
	g.PUT("/:nsId/k8sCluster/:k8sClusterId/k8sNodeGroup/:k8sNodeGroupName/autoscaleSize", rest_resource.RestPutChangeK8sNodeGroupAutoscaleSize)
	g.GET("/:nsId/k8sCluster/:k8sClusterId", rest_resource.RestGetK8sCluster, middleware.TimeoutWithConfig(timeoutConfig),
		middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(2)))
	g.GET("/:nsId/k8sCluster", rest_resource.RestGetAllK8sCluster, middleware.TimeoutWithConfig(timeoutConfig),
		middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(2)))
	g.DELETE("/:nsId/k8sCluster/:k8sClusterId", rest_resource.RestDeleteK8sCluster)
	g.DELETE("/:nsId/k8sCluster", rest_resource.RestDeleteAllK8sCluster)
	g.PUT("/:nsId/k8sCluster/:k8sClusterId/upgrade", rest_resource.RestPutUpgradeK8sCluster)
	g.GET("/:nsId/k8sCluster/:k8sClusterId/token", rest_resource.RestGetK8sClusterToken,
		middleware.TimeoutWithConfig(timeoutConfig),
		middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(2)))
	g.GET("/:nsId/k8sCluster/:k8sClusterId/kubeconfig", rest_resource.RestGetK8sClusterKubeconfig,
		middleware.TimeoutWithConfig(timeoutConfig),
		middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(2)))
	// No TimeoutWithConfig (deprecated): each CB-Spider call is bounded by its own 30s client timeout
	g.POST("/:nsId/k8sCluster/kubeconfig", rest_resource.RestPostMergedKubeconfig,
		middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(2)))

	e.POST("/tumblebug/k8sClusterRecommendNode", rest_resource.RestRecommendK8sNode)
	e.POST("/tumblebug/k8sClusterDynamicCheckRequest", rest_resource.RestPostK8sClusterDynamicCheckRequest)
	g.POST("/:nsId/k8sClusterDynamic", rest_resource.RestPostK8sClusterDynamic)
	g.POST("/:nsId/k8sMultiClusterDynamic", rest_resource.RestPostK8sMultiClusterDynamic)
	g.POST("/:nsId/k8sClusterRecommendNodeCount", rest_resource.RestRecommendK8sNodeCount)
	g.POST("/:nsId/k8sCluster/:k8sClusterId/k8sNodeGroupDynamic", rest_resource.RestPostK8sNodeGroupDynamic)

	// Template-based K8s multi-cluster provisioning
	g.POST("/:nsId/k8sCluster/template/:templateId", rest_resource.RestPostK8sMultiClusterDynamicFromTemplate)

	// Template extraction from existing K8s cluster
	g.POST("/:nsId/k8sCluster/:k8sClusterId/extractTemplate", rest_resource.RestPostK8sClusterExtractTemplate)

	// K8s Cluster Dynamic Template Management
	g.POST("/:nsId/template/k8sCluster", rest_resource.RestPostK8sClusterDynamicTemplate)
	g.GET("/:nsId/template/k8sCluster", rest_resource.RestGetAllK8sClusterDynamicTemplate)
	g.GET("/:nsId/template/k8sCluster/:templateId", rest_resource.RestGetK8sClusterDynamicTemplate)
	g.PUT("/:nsId/template/k8sCluster/:templateId", rest_resource.RestPutK8sClusterDynamicTemplate)
	g.DELETE("/:nsId/template/k8sCluster/:templateId", rest_resource.RestDeleteK8sClusterDynamicTemplate)
	g.DELETE("/:nsId/template/k8sCluster", rest_resource.RestDeleteAllK8sClusterDynamicTemplate)
	g.GET("/:nsId/control/k8sCluster/:k8sClusterId", rest_resource.RestGetControlK8sCluster)

	// K8s node autoscaler settings (CSP side via CB-Spider)
	g.GET("/:nsId/k8sCluster/:k8sClusterId/autoscaler", rest_resource.RestGetK8sClusterAutoscaler)
	g.PUT("/:nsId/k8sCluster/:k8sClusterId/autoscaler", rest_resource.RestPutK8sClusterAutoscaler)

	// K8s node group labels and taints (CSP node group configuration via CB-Spider)
	g.GET("/:nsId/k8sCluster/:k8sClusterId/k8sNodeGroup/:k8sNodeGroupName/labels", rest_resource.RestGetK8sNodeGroupLabels)
	g.PUT("/:nsId/k8sCluster/:k8sClusterId/k8sNodeGroup/:k8sNodeGroupName/labels", rest_resource.RestPutK8sNodeGroupLabels)

	// K8s storage (abstract storage types; CSP side via CB-Spider only, cluster-internal objects as manifests)
	g.GET("/:nsId/k8sCluster/:k8sClusterId/storageDriver", rest_resource.RestGetAllK8sClusterStorageDriver)
	g.PUT("/:nsId/k8sCluster/:k8sClusterId/storageDriver", rest_resource.RestPutK8sClusterStorageDriver)
	g.DELETE("/:nsId/k8sCluster/:k8sClusterId/storageDriver/:kind", rest_resource.RestDeleteK8sClusterStorageDriver)
	g.PUT("/:nsId/k8sCluster/:k8sClusterId/storage", rest_resource.RestPutK8sClusterStorage)
	g.GET("/:nsId/k8sCluster/:k8sClusterId/storage", rest_resource.RestGetK8sClusterStorage)
	g.GET("/:nsId/k8sCluster/:k8sClusterId/storageClassManifest", rest_resource.RestGetK8sClusterStorageClassManifest)
	g.PUT("/:nsId/k8sStorage", rest_resource.RestPutK8sMultiClusterStorage)
	g.GET("/:nsId/k8sStorage", rest_resource.RestGetK8sMultiClusterStorage)
	g.GET("/:nsId/k8sStorageClassManifest", rest_resource.RestGetK8sMultiClusterStorageClassManifest)
	g.GET("/:nsId/k8sLeftoverVolume", rest_resource.RestGetAllK8sLeftoverVolume)
	g.DELETE("/:nsId/k8sLeftoverVolume/:cspDiskId", rest_resource.RestDeleteK8sLeftoverVolume)

	// Network Load Balancer
	g.POST("/:nsId/infra/:infraId/mcSwNlb", rest_infra.RestPostMcNLB)
	g.POST("/:nsId/infra/:infraId/nlb", rest_infra.RestPostNLB)
	g.GET("/:nsId/infra/:infraId/nlb/:resourceId", rest_infra.RestGetNLB)
	g.GET("/:nsId/infra/:infraId/nlb", rest_infra.RestGetAllNLB)
	// Namespace-wide NLB listing (read-only; NLBs are created under an Infra)
	g.GET("/:nsId/resources/nlb", rest_infra.RestGetAllNLBInNs)
	// Namespace-wide Node listing (read-only; Nodes are created under an Infra)
	g.GET("/:nsId/resources/node", rest_infra.RestGetAllNodeInNs)
	// g.PUT("/:nsId/infra/:infraId/nlb/:resourceId", rest_infra.RestPutNLB)
	g.DELETE("/:nsId/infra/:infraId/nlb/:resourceId", rest_infra.RestDelNLB)
	g.DELETE("/:nsId/infra/:infraId/nlb", rest_infra.RestDelAllNLB)
	g.GET("/:nsId/infra/:infraId/nlb/:resourceId/healthz", rest_infra.RestGetNLBHealth)

	// Node snapshot -> creates one customImage and 'n' dataDisks
	g.POST("/:nsId/infra/:infraId/node/:nodeId/snapshot", rest_infra.RestPostInfraNodeSnapshot)
	// Infra snapshot -> creates snapshots for first running Node in each nodegroup (parallel)
	g.POST("/:nsId/infra/:infraId/snapshot", rest_infra.RestPostInfraSnapshot)
	// Build agnostic image -> create Infra, execute commands, take snapshots, and cleanup
	g.POST("/:nsId/buildAgnosticImage", rest_infra.RestPostBuildAgnosticImage)

	// These REST APIs are for dev/test only
	g.POST("/:nsId/infra/:infraId/nlb/:resourceId/node", rest_infra.RestAddNLBNodes)
	g.DELETE("/:nsId/infra/:infraId/nlb/:resourceId/node", rest_infra.RestRemoveNLBNodes)

	// Resource Management
	g.POST("/:nsId/resources/dataDisk", rest_resource.RestPostDataDisk)
	g.GET("/:nsId/resources/dataDisk/:resourceId", rest_resource.RestGetResource)
	g.GET("/:nsId/resources/dataDisk", rest_resource.RestGetAllResources)
	g.PUT("/:nsId/resources/dataDisk/:resourceId", rest_resource.RestPutDataDisk)
	g.DELETE("/:nsId/resources/dataDisk/:resourceId", rest_resource.RestDelResource)
	g.PUT("/:nsId/resources/dataDisk/:resourceId/restore", rest_resource.RestRestoreResource)
	g.DELETE("/:nsId/resources/dataDisk", rest_resource.RestDelAllResources)
	g.DELETE("/:nsId/deregisterResource/dataDisk/:resourceId", rest_resource.RestDeregisterResource)
	g.GET("/:nsId/infra/:infraId/node/:nodeId/dataDisk", rest_resource.RestGetNodeDataDisk)
	g.POST("/:nsId/infra/:infraId/node/:nodeId/dataDisk", rest_resource.RestPostNodeDataDisk)
	g.PUT("/:nsId/infra/:infraId/node/:nodeId/dataDisk", rest_resource.RestPutNodeDataDisk)

	g.POST("/:nsId/resources/image", rest_resource.RestPostImage)
	g.GET("/:nsId/resources/image/:imageId", rest_resource.RestGetImage)
	g.GET("/:nsId/resources/image", rest_resource.RestGetAllResources)
	g.PUT("/:nsId/resources/image/:imageId", rest_resource.RestPutImage)
	g.DELETE("/:nsId/resources/image/:resourceId", rest_resource.RestDelResource)
	g.DELETE("/:nsId/resources/image", rest_resource.RestDelAllResources)

	g.POST("/:nsId/resources/customImage", rest_resource.RestPostCustomImage)
	g.GET("/:nsId/resources/customImage/:resourceId", rest_resource.RestGetResource)
	g.GET("/:nsId/resources/customImage", rest_resource.RestGetAllResources)
	// g.PUT("/:nsId/resources/customImage/:resourceId", rest_resource.RestPutCustomImage)
	g.DELETE("/:nsId/resources/customImage/:resourceId", rest_resource.RestDelResource)
	g.DELETE("/:nsId/resources/customImage", rest_resource.RestDelAllResources)
	g.DELETE("/:nsId/deregisterResource/customImage/:resourceId", rest_resource.RestDeregisterResource)

	g.POST("/:nsId/resources/sshKey", rest_resource.RestPostSshKey)
	g.GET("/:nsId/resources/sshKey/:resourceId", rest_resource.RestGetResource)
	g.GET("/:nsId/resources/sshKey", rest_resource.RestGetAllResources)
	g.PUT("/:nsId/resources/sshKey/:resourceId", rest_resource.RestPutSshKey)
	g.PUT("/:nsId/resources/sshKey/:resourceId/complement", rest_resource.RestComplementSshKey)
	g.DELETE("/:nsId/resources/sshKey/:resourceId", rest_resource.RestDelResource)
	g.PUT("/:nsId/resources/sshKey/:resourceId/restore", rest_resource.RestRestoreResource)
	g.DELETE("/:nsId/resources/sshKey", rest_resource.RestDelAllResources)
	g.DELETE("/:nsId/deregisterResource/sshKey/:resourceId", rest_resource.RestDeregisterResource)

	g.POST("/:nsId/resources/spec", rest_resource.RestPostSpec)
	g.GET("/:nsId/resources/spec/:resourceId", rest_resource.RestGetSpec)
	g.GET("/:nsId/resources/spec/:resourceId/diskOptions", rest_resource.RestGetSpecDiskOptions)
	g.PUT("/:nsId/resources/spec/:resourceId", rest_resource.RestPutSpec)
	g.DELETE("/:nsId/resources/spec/:resourceId", rest_resource.RestDelResource)

	e.POST("/tumblebug/availableRegionZonesForSpec", rest_resource.RestGetAvailableRegionZonesForSpec)
	e.POST("/tumblebug/availableRegionZonesForSpecList", rest_resource.RestGetAvailableRegionZonesForSpecList)
	e.GET("/tumblebug/availableZonesForSpec", rest_resource.RestGetAvailableZonesForSpec)
	g.POST("/:nsId/updateExistingSpecListByAvailableRegionZones", rest_resource.RestUpdateExistingSpecListByAvailableRegionZones)

	e.POST("/tumblebug/fetchSpecs", rest_resource.RestFetchSpecs)
	e.POST("/tumblebug/fetchPrice", rest_resource.RestFetchPrice)
	e.POST("/tumblebug/updateSpecsFromAsset", rest_resource.RestUpdateSpecsFromAsset)
	g.POST("/:nsId/resources/filterSpecsByRange", rest_resource.RestFilterSpecsByRange)

	e.POST("/tumblebug/fetchImages", rest_resource.RestFetchImages)
	e.POST("/tumblebug/fetchImagesAsync", rest_resource.RestFetchImagesAsync)
	e.GET("/tumblebug/fetchImagesResult", rest_resource.RestGetFetchImagesAsyncResult)
	e.POST("/tumblebug/updateImagesFromAsset", rest_resource.RestUpdateImagesFromAsset)
	g.POST("/:nsId/resources/searchImage", rest_resource.RestSearchImage)
	g.GET("/:nsId/resources/searchImageOptions", rest_resource.RestSearchImageOptions)

	g.POST("/:nsId/resources/securityGroup", rest_resource.RestPostSecurityGroup)
	g.GET("/:nsId/resources/securityGroup/:resourceId", rest_resource.RestGetResource)
	g.GET("/:nsId/resources/securityGroup", rest_resource.RestGetAllResources)
	g.PUT("/:nsId/resources/securityGroup/:resourceId", rest_resource.RestPutSecurityGroup)
	g.DELETE("/:nsId/resources/securityGroup/:resourceId", rest_resource.RestDelResource)
	g.PUT("/:nsId/resources/securityGroup/:resourceId/restore", rest_resource.RestRestoreResource)
	g.DELETE("/:nsId/resources/securityGroup", rest_resource.RestDelAllResources)
	g.DELETE("/:nsId/deregisterResource/securityGroup/:resourceId", rest_resource.RestDeregisterResource)

	g.POST("/:nsId/resources/securityGroup/:securityGroupId/rules", rest_resource.RestPostFirewallRules)
	g.DELETE("/:nsId/resources/securityGroup/:securityGroupId/rules", rest_resource.RestDelFirewallRules)

	// Template-based SecurityGroup provisioning
	g.POST("/:nsId/resources/securityGroup/template/:templateId", rest_resource.RestPostSecurityGroupFromTemplate)

	// SecurityGroup Template Management
	g.POST("/:nsId/template/securityGroup", rest_resource.RestPostSecurityGroupTemplate)
	g.GET("/:nsId/template/securityGroup", rest_resource.RestGetAllSecurityGroupTemplate)
	g.GET("/:nsId/template/securityGroup/:templateId", rest_resource.RestGetSecurityGroupTemplate)
	g.PUT("/:nsId/template/securityGroup/:templateId", rest_resource.RestPutSecurityGroupTemplate)
	g.DELETE("/:nsId/template/securityGroup/:templateId", rest_resource.RestDeleteSecurityGroupTemplate)
	g.DELETE("/:nsId/template/securityGroup", rest_resource.RestDeleteAllSecurityGroupTemplate)

	// Network management: vNet
	g.POST("/:nsId/resources/vNet", rest_resource.RestPostVNet)
	g.GET("/:nsId/resources/vNet/:vNetId", rest_resource.RestGetVNet)
	g.GET("/:nsId/resources/vNet", rest_resource.RestGetAllResources)
	// g.PUT("/:nsId/resources/vNet/:resourceId", rest_resource.RestPutVNet)
	g.DELETE("/:nsId/resources/vNet/:vNetId", rest_resource.RestDelVNet)
	g.PUT("/:nsId/resources/vNet/:vNetId/restore", rest_resource.RestRestoreResource)
	g.DELETE("/:nsId/resources/vNet", rest_resource.RestDelAllResources)
	g.PUT("/:nsId/resources/vNet/reconcile", rest_resource.RestReconcileAllVNets)
	g.PUT("/:nsId/resources/vNet/:vNetId/reconcile", rest_resource.RestReconcileVNet)
	g.POST("/:nsId/resources/vNet/reconcile/prune", rest_resource.RestPruneVNets)

	// Template-based vNet provisioning
	g.POST("/:nsId/resources/vNet/template/:templateId", rest_resource.RestPostVNetFromTemplate)

	// vNet Template Management
	g.POST("/:nsId/template/vNet", rest_resource.RestPostVNetTemplate)
	g.GET("/:nsId/template/vNet", rest_resource.RestGetAllVNetTemplate)
	g.GET("/:nsId/template/vNet/:templateId", rest_resource.RestGetVNetTemplate)
	g.PUT("/:nsId/template/vNet/:templateId", rest_resource.RestPutVNetTemplate)
	g.DELETE("/:nsId/template/vNet/:templateId", rest_resource.RestDeleteVNetTemplate)
	g.DELETE("/:nsId/template/vNet", rest_resource.RestDeleteAllVNetTemplate)

	// Network management: subnet associated with vNet
	g.POST("/:nsId/resources/vNet/:vNetId/subnet", rest_resource.RestPostSubnet)
	g.GET("/:nsId/resources/vNet/:vNetId/subnet/:subnetId", rest_resource.RestGetSubnet)
	g.GET("/:nsId/resources/vNet/:vNetId/subnet", rest_resource.RestGetListSubnet)
	// g.PUT("/:nsId/resources/vNet/:vNetId/subnet/:subnetId", rest_resource.RestPutSubnet)
	g.DELETE("/:nsId/resources/vNet/:vNetId/subnet/:subnetId", rest_resource.RestDelSubnet)
	// g.DELETE("/:nsId/resources/vNet/:vNetId/subnet", rest_resource.RestDelAllSubnet)

	// Network management: register vNet and/or subnets, which was created in CSP
	g.POST("/:nsId/registerCspResource/vNet", rest_resource.RestPostRegisterVNet)
	g.DELETE("/:nsId/deregisterResource/vNet/:vNetId", rest_resource.RestDeleteDeregisterVNet)
	g.POST("/:nsId/registerCspResource/vNet/:vNetId/subnet", rest_resource.RestPostRegisterSubnet)
	g.DELETE("/:nsId/deregisterResource/vNet/:vNetId/subnet/:subnetId", rest_resource.RestDeleteDeregisterSubnet)

	// NLB support information
	e.GET("/tumblebug/nlb/support", rest_infra.RestGetNLBSupport)

	// Object Storage support information
	e.GET("/tumblebug/objectStorage/support", rest_resource.RestGetObjectStorageSupport)

	// RDBMS support information: static, CSP-wide reference matrix (no Spider call)
	e.GET("/tumblebug/rdbms/support", rest_resource.RestGetRDBMSSupport)
	e.GET("/tumblebug/disk/support", rest_resource.RestGetDiskSupport)
	// RDBMS capability information: live, per-connection query (Spider call)
	e.GET("/tumblebug/rdbms/capability", rest_resource.RestGetRDBMSCapability)

	// RDBMS instance lifecycle management
	g.POST("/:nsId/resources/rdbms", rest_resource.RestPostRDBMS)
	g.POST("/:nsId/resources/rdbms/validate", rest_resource.RestValidateRDBMS)
	g.GET("/:nsId/resources/rdbms", rest_resource.RestGetAllResources)
	g.GET("/:nsId/resources/rdbms/:rdbmsId", rest_resource.RestGetRDBMS)
	g.DELETE("/:nsId/resources/rdbms/:rdbmsId", rest_resource.RestDeleteRDBMS)
	g.PUT("/:nsId/resources/rdbms/reconcile", rest_resource.RestReconcileAllRDBMS)
	g.PUT("/:nsId/resources/rdbms/:rdbmsId/reconcile", rest_resource.RestReconcileRDBMS)
	g.POST("/:nsId/resources/rdbms/reconcile/prune", rest_resource.RestPruneRDBMS)

	// RDBMS internal logical database CRUD
	g.POST("/:nsId/resources/rdbms/:rdbmsId/database", rest_resource.RestPostRDBMSDatabase)
	g.GET("/:nsId/resources/rdbms/:rdbmsId/database", rest_resource.RestGetRDBMSDatabases)
	g.DELETE("/:nsId/resources/rdbms/:rdbmsId/database/:dbName", rest_resource.RestDeleteRDBMSDatabase)
	g.GET("/:nsId/resources/rdbms/:rdbmsId/secure-transport", rest_resource.RestGetRDBMSSecureTransport)

	// Object Storage management
	g.PUT("/:nsId/resources/objectStorage", rest_resource.RestCreateObjectStorage)
	g.GET("/:nsId/resources/objectStorage", rest_resource.RestGetAllResources)
	g.GET("/:nsId/resources/objectStorage/:osId", rest_resource.RestGetObjectStorage)
	g.DELETE("/:nsId/resources/objectStorage/:osId", rest_resource.RestDeleteObjectStorage)
	g.HEAD("/:nsId/resources/objectStorage/:osId", rest_resource.RestCheckObjectStorageExistance)
	g.GET("/:nsId/resources/objectStorage/:osId/location", rest_resource.RestGetObjectStorageLocation)
	g.PUT("/:nsId/resources/objectStorage/reconcile", rest_resource.RestReconcileAllObjectStorages)
	g.PUT("/:nsId/resources/objectStorage/:osId/reconcile", rest_resource.RestReconcileObjectStorage)
	g.POST("/:nsId/resources/objectStorage/reconcile/prune", rest_resource.RestPruneObjectStorages)

	// Object Storage management - CORS
	g.PUT("/:nsId/resources/objectStorage/:osId/cors", rest_resource.RestSetObjectStorageCORS)
	g.GET("/:nsId/resources/objectStorage/:osId/cors", rest_resource.RestGetObjectStorageCORS)
	g.DELETE("/:nsId/resources/objectStorage/:osId/cors", rest_resource.RestDeleteObjectStorageCORS)

	// Object Storage management - Versioning
	g.PUT("/:nsId/resources/objectStorage/:osId/versioning", rest_resource.RestSetObjectStorageVersioning)
	g.GET("/:nsId/resources/objectStorage/:osId/versioning", rest_resource.RestGetObjectStorageVersioning)
	g.GET("/:nsId/resources/objectStorage/:osId/versions", rest_resource.RestListObjectVersions)
	g.DELETE("/:nsId/resources/objectStorage/:osId/versions/:objectKey", rest_resource.RestDeleteVersionedObject)

	// Object operations within Object Storage
	g.POST("/:nsId/resources/objectStorage/:osId/object/:objectKey/presignedUrl", rest_resource.RestGeneratePresignedURL)
	g.HEAD("/:nsId/resources/objectStorage/:osId/object/:objectKey", rest_resource.RestGetDataObjectInfo)
	g.GET("/:nsId/resources/objectStorage/:osId/object", rest_resource.RestListDataObjects)
	g.DELETE("/:nsId/resources/objectStorage/:osId/object/:objectKey", rest_resource.RestDeleteDataObject)

	// Global DNS management (functional only)
	e.PUT("/tumblebug/resources/globalDns/record", rest_resource.RestPutGlobalDnsRecord)
	e.GET("/tumblebug/resources/globalDns/record", rest_resource.RestGetGlobalDnsRecord)
	e.DELETE("/tumblebug/resources/globalDns/record", rest_resource.RestDeleteGlobalDnsRecord)
	e.DELETE("/tumblebug/resources/globalDns/records", rest_resource.RestBulkDeleteGlobalDnsRecord)
	e.GET("/tumblebug/resources/globalDns/hostedZone", rest_resource.RestGetHostedZones)

	/*
		g.POST("/:nsId/resources/publicIp", resource.RestPostPublicIp)
		g.GET("/:nsId/resources/publicIp/:publicIpId", resource.RestGetPublicIp)
		g.GET("/:nsId/resources/publicIp", resource.RestGetAllPublicIp)
		g.PUT("/:nsId/resources/publicIp/:publicIpId", resource.RestPutPublicIp)
		g.DELETE("/:nsId/resources/publicIp/:publicIpId", resource.RestDelPublicIp)
		g.DELETE("/:nsId/resources/publicIp", resource.RestDelAllPublicIp)

		g.POST("/:nsId/resources/vNic", resource.RestPostVNic)
		g.GET("/:nsId/resources/vNic/:vNicId", resource.RestGetVNic)
		g.GET("/:nsId/resources/vNic", resource.RestGetAllVNic)
		g.PUT("/:nsId/resources/vNic/:vNicId", resource.RestPutVNic)
		g.DELETE("/:nsId/resources/vNic/:vNicId", resource.RestDelVNic)
		g.DELETE("/:nsId/resources/vNic", resource.RestDelAllVNic)
	*/

	// We cannot use these wildcard method below.
	// https://github.com/labstack/echo/issues/382
	//g.DELETE("/:nsId/resources/:resourceType/:resourceId", resource.RestDelResource)
	//g.DELETE("/:nsId/resources/:resourceType", resource.RestDelAllResources)

	g.GET("/:nsId/checkResource/:resourceType/:resourceId", rest_resource.RestCheckResource)
	g.GET("/:nsId/checkInfra/:infraId", rest_infra.RestCheckInfra)
	g.GET("/:nsId/infra/:infraId/checkNode/:nodeId", rest_infra.RestCheckNode)

	// g.POST("/:nsId/registerExistingResources", rest_resource.RestRegisterExistingResources)

	// Temporal test API for development of UpdateAssociatedObjectList
	g.PUT("/:nsId/testAddObjectAssociation/:resourceType/:resourceId", rest_resource.RestTestAddObjectAssociation)
	g.PUT("/:nsId/testDeleteObjectAssociation/:resourceType/:resourceId", rest_resource.RestTestDeleteObjectAssociation)
	g.GET("/:nsId/testGetAssociatedObjectCount/:resourceType/:resourceId", rest_resource.RestTestGetAssociatedObjectCount)

	selfEndpoint := strings.Split(model.SelfEndpoint, ":")
	selfIp := selfEndpoint[0]
	selfPort := selfEndpoint[1]

	apiServer := fmt.Sprintf("http://%s:%s/tumblebug/readyz", selfIp, selfPort)
	//apiDashboard := fmt.Sprintf("http://%s:%s", selfIp, "1325")
	apiDashboard := fmt.Sprintf("http://%s:%s/tumblebug/api", selfIp, selfPort)
	mapUI := fmt.Sprintf("http://%s:%s", selfIp, "1324")

	fmt.Print(resetColor)
	fmt.Printf(" Default Namespace: %s%s%s\n", warningColor, model.DefaultNamespace, resetColor)
	fmt.Printf(" Default CredentialHolder: %s%s%s\n\n", warningColor, model.DefaultCredentialHolder, resetColor)
	fmt.Printf(" API Endpoint: %s%s%s\n", warningColor, apiServer, resetColor)
	fmt.Println(" ")
	fmt.Printf(" MapUI (Simple GUI): %s%s%s\n", warningColor, mapUI, resetColor)
	fmt.Printf(" SwaggerUI (API Dashboard): %s%s%s\n", warningColor, apiDashboard, resetColor)
	// Check if auth is enabled and print message accordingly
	if authEnabled {
		fmt.Printf(" %s(Check ENV to get the API username and password)%s\n", titleColor, resetColor)
	}

	fmt.Println("\n ")

	// A context for graceful shutdown (It is based on the signal package)
	// NOTE -
	// Use os.Interrupt Ctrl+C or Ctrl+Break on Windows
	// Use syscall.KILL for Kill(can't be caught or ignored) (POSIX)
	// Use syscall.SIGTERM for Termination (ANSI)
	// Use syscall.SIGINT for Terminal interrupt (ANSI)
	// Use syscall.SIGQUIT for Terminal quit (POSIX)
	gracefulShutdownContext, stop := signal.NotifyContext(context.TODO(),
		os.Interrupt, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer stop()

	// Shutdown timeout for in-flight requests (long-running provisioning/command handlers)
	shutdownTimeoutMs, err := strconv.Atoi(common.NVL(os.Getenv("TB_SHUTDOWN_TIMEOUT_MS"), "10000"))
	if err != nil || shutdownTimeoutMs <= 0 {
		shutdownTimeoutMs = 10000
	}
	shutdownTimeout := time.Duration(shutdownTimeoutMs) * time.Millisecond

	// Wait graceful shutdown (and then main thread will be finished)
	var wg sync.WaitGroup

	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()

		// Block until a signal is triggered
		<-gracefulShutdownContext.Done()

		// Mark not-ready first so health checks (/readyz) stop routing traffic to this instance
		model.SystemReady = false

		log.Info().Msgf("Stopping CB-Tumblebug API Server gracefully... (within %s)", shutdownTimeout)
		ctx, cancel := context.WithTimeout(context.TODO(), shutdownTimeout)
		defer cancel()

		if err := e.Shutdown(ctx); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				log.Error().Err(err).Msg("Graceful shutdown timed out; forcing close")
			} else {
				log.Error().Err(err).Msg("Graceful shutdown failed; forcing close")
			}
			if err := e.Close(); err != nil {
				log.Error().Err(err).Msg("Error in force-closing CB-Tumblebug API Server")
			}
		}
	}(&wg)

	model.SystemReady = true

	// Auto-detect initialization status by checking existing connection configs
	// If connection configs already exist (from previous init.py run), set SystemInitialized to true
	connConfigList, err := common.GetConnConfigList("", true, true)
	if err == nil && len(connConfigList.Connectionconfig) > 0 {
		model.SystemInitialized = true
		log.Info().Msgf("Auto-detected %d existing connection configs. SystemInitialized set to true.", len(connConfigList.Connectionconfig))
	} else {
		log.Info().Msg("No existing connection configs found. Waiting for init.py to complete initialization.")
	}

	if err := e.Start(":" + selfPort); err != nil && err != http.ErrServerClosed {
		log.Error().Err(err).Msg("Error in Starting CB-Tumblebug API Server")
		e.Logger.Panic("Shuttig down the server: ", err)
	}

	wg.Wait()
}

// rateLimiterFromEnv builds a per-client-IP token-bucket limiter. The env value is "rate:burst"
// (requests per second, burst size); an unset or malformed value keeps the defaults. Rejected
// requests get 429 with Retry-After so clients can back off.
func rateLimiterFromEnv(envName string, defRate, defBurst int) echo.MiddlewareFunc {
	r, b := defRate, defBurst
	if v := strings.TrimSpace(os.Getenv(envName)); v != "" {
		parts := strings.SplitN(v, ":", 2)
		if n, err := strconv.Atoi(parts[0]); err == nil && n > 0 {
			r = n
			b = n
		}
		if len(parts) == 2 {
			if n, err := strconv.Atoi(parts[1]); err == nil && n > 0 {
				b = n
			}
		}
	}
	store := middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
		Rate: rate.Limit(r), Burst: b, ExpiresIn: 3 * time.Minute,
	})
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Store: store,
		DenyHandler: func(c echo.Context, identifier string, err error) error {
			c.Response().Header().Set("Retry-After", "1")
			return c.JSON(http.StatusTooManyRequests, map[string]string{"message": "rate limit exceeded"})
		},
	})
}
