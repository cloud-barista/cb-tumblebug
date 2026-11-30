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

// Package resource is to handle REST API for resource
package resource

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	clientManager "github.com/cloud-barista/cb-tumblebug/src/core/common/client"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/core/resource"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
)

// RestPostImage godoc
// @ID PostImage
// @Summary Register image
// @Description Register image
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param action query string true "registeringMethod" Enums(registerWithInfo, registerWithId)
// @Param nsId path string true "Namespace ID" default(system)
// @Param imageInfo body model.ImageInfo false "Specify details of a image object (cspResourceName, guestOS, description, ...) manually"
// @Param imageReq body model.ImageReq false "Specify (name, connectionName, cspImageName) to register an image object automatically"
// @Param update query boolean false "Force update to existing image object" default(false)
// @Success 200 {object} model.ImageInfo
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/image [post]
func RestPostImage(c echo.Context) error {

	nsId := c.Param("nsId")

	action := c.QueryParam("action")
	updateStr := c.QueryParam("update")
	update, err := strconv.ParseBool(updateStr)
	if err != nil {
		update = false
	}

	log.Debug().Msg("[POST Image] (action: " + action + ")")
	/*
		if action == "create" {
			log.Debug().Msg("[Creating Image]")
			content, _ := createImage(nsId, u)
			return c.JSON(http.StatusCreated, content)

		} else */
	if action == "registerWithInfo" {
		log.Debug().Msg("[Registering Image with info]")
		u := &model.ImageInfo{}
		if err := c.Bind(u); err != nil {
			return clientManager.EndRequestWithLog(c, err, nil)
		}
		content, err := resource.RegisterImageWithInfo(nsId, u, update)
		return clientManager.EndRequestWithLog(c, err, content)
	} else if action == "registerWithId" {
		log.Debug().Msg("[Registering Image with ID]")
		u := &model.ImageReq{}
		if err := c.Bind(u); err != nil {
			return clientManager.EndRequestWithLog(c, err, nil)
		}
		content, err := resource.RegisterImageWithId(nsId, u, update, false)
		return clientManager.EndRequestWithLog(c, err, content)
	} else {
		err := fmt.Errorf("You must specify: action=registerWithInfo or action=registerWithId")
		return clientManager.EndRequestWithLog(c, err, nil)
	}

}

// RestPutImage godoc
// @ID PutImage
// @Summary Update image
// @Description Update image
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param imageInfo body model.ImageInfo true "Details for an image object"
// @Param nsId path string true "Namespace ID" default(system)
// @Param imageId path string true "Image ID ({providerName}+{regionName}+{cspImageName})"
// @Success 200 {object} model.ImageInfo
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/image/{imageId} [put]
func RestPutImage(c echo.Context) error {

	nsId := c.Param("nsId")
	resourceId := c.Param("imageId")
	resourceId = strings.ReplaceAll(resourceId, " ", "+")
	resourceId = strings.ReplaceAll(resourceId, "%2B", "+")

	u := &model.ImageInfo{}
	if err := c.Bind(u); err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	content, err := resource.UpdateImage(nsId, resourceId, *u, false)

	return clientManager.EndRequestWithLog(c, err, content)
}

// Request structure for RestLookupImage
type RestLookupImageRequest struct {
	ConnectionName string `json:"connectionName"`
	CspImageName   string `json:"cspImageName"`
}

// RestLookupImage godoc
// @ID LookupImage
// @Summary Lookup image (for debugging purposes)
// @Description Lookup image (for debugging purposes)
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param lookupImageReq body RestLookupImageRequest true "Specify connectionName, cspImageName"
// @Success 200 {object} model.SpiderImageInfo
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /lookupImage [post]
func RestLookupImage(c echo.Context) error {

	u := &RestLookupImageRequest{}
	if err := c.Bind(u); err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	log.Debug().Msg("[Lookup image]: " + u.CspImageName)
	content, err := resource.LookupImage(u.ConnectionName, u.CspImageName)
	return clientManager.EndRequestWithLog(c, err, content)

}

// RestLookupImageList godoc
// @ID LookupImageList
// @Summary Lookup image list (for debugging purposes)
// @Description Lookup image list (for debugging purposes)
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param lookupImagesReq body common.TbConnectionName true "Specify connectionName"
// @Success 200 {object} model.SpiderImageList
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /lookupImages [post]
func RestLookupImageList(c echo.Context) error {

	u := &RestLookupImageRequest{}
	if err := c.Bind(u); err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	log.Debug().Msg("[Lookup images]")
	content, err := resource.LookupImageList(u.ConnectionName)
	return clientManager.EndRequestWithLog(c, err, content)

}

// RestFetchImages godoc
// @ID FetchImages
// @Summary Fetch images for regions of each CSP synchronously
// @Description Fetch images waiting for completion.
// @Description
// @Description **Provider Selection Options:**
// @Description - `targetProviders`: Specify exact providers to fetch (e.g., ["aws", "gcp"]). When set, only these providers are processed and `excludedProviders` is ignored.
// @Description - `excludedProviders`: Specify providers to skip (e.g., ["azure"]). Only used when `targetProviders` is not set.
// @Description - `regionAgnosticProviders`: Providers where images are shared across regions (e.g., ["gcp"]). Only one region will be fetched per provider.
// @Description
// @Description **Note:** `regionAgnosticProviders` should only contain providers that are also in `targetProviders` (or not excluded).
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param fetchOption body model.ImageFetchOption true "Fetch option"
// @Success 202 {object} resource.FetchImagesAsyncResult
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /fetchImages [post]
func RestFetchImages(c echo.Context) error {
	nsId := model.SystemCommonNs

	reqBody := &model.ImageFetchOption{}
	if err := c.Bind(reqBody); err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	content, err := resource.FetchImagesForAllConnConfigs(nsId, reqBody)
	if err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	return clientManager.EndRequestWithLog(c, err, content)
}

// RestFetchImagesAsync godoc
// @ID FetchImagesAsync
// @Summary Fetch images asynchronously
// @Description Fetch images in the background without waiting for completion.
// @Description
// @Description **Provider Selection Options:**
// @Description - `targetProviders`: Specify exact providers to fetch (e.g., ["aws", "gcp"]). When set, only these providers are processed and `excludedProviders` is ignored.
// @Description - `excludedProviders`: Specify providers to skip (e.g., ["azure"]). Only used when `targetProviders` is not set.
// @Description - `regionAgnosticProviders`: Providers where images are shared across regions (e.g., ["gcp"]). Only one region will be fetched per provider.
// @Description
// @Description **Note:** `regionAgnosticProviders` should only contain providers that are also in `targetProviders` (or not excluded).
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param fetchOption body model.ImageFetchOption true "Fetch option"
// @Success 202 {object} model.SimpleMsg
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /fetchImagesAsync [post]
func RestFetchImagesAsync(c echo.Context) error {
	nsId := model.SystemCommonNs

	reqBody := &model.ImageFetchOption{}
	if err := c.Bind(reqBody); err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	err := resource.FetchImagesForAllConnConfigsAsync(nsId, reqBody)
	if err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	content := map[string]string{
		"message": "Started fetching images in the background. Check server logs for progress."}

	return c.JSON(202, content)
}

// RestGetFetchImagesAsyncResult godoc
// @ID GetFetchImagesAsyncResult
// @Summary Get result of asynchronous image fetching
// @Description Get detailed results from the last asynchronous image fetch operation
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Success 200 {object} resource.FetchImagesAsyncResult
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /fetchImagesResult [get]
func RestGetFetchImagesAsyncResult(c echo.Context) error {
	nsId := model.SystemCommonNs

	result, err := resource.GetFetchImagesAsyncResult(nsId)
	if err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	return clientManager.EndRequestWithLog(c, nil, result)
}

// RestUpdateImagesFromAsset godoc
// @ID UpdateImagesFromAsset
// @Summary Update images from cloudimage.csv asset file
// @Description Update image information based on the cloudimage.csv asset file
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Success 202 {object} resource.FetchImagesAsyncResult
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /updateImagesFromAsset [post]
func RestUpdateImagesFromAsset(c echo.Context) error {

	nsId := model.SystemCommonNs
	result, err := resource.UpdateImagesFromAsset(nsId)
	if err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	return clientManager.EndRequestWithLog(c, nil, result)
}

// RestGetImage godoc
// @ID GetImage
// @Summary Get image
// @Description GetImage returns an image object if there are matched images for the given namespace and imageKey(imageId)
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(system)
// @Param imageId path string true "(Note: imageId param will be refined in next release, enabled for temporal support) This param accepts several input forms: 1) provider+imageId, 2) provider+region+imageId, 3) imageId. For exact matching, use provider+imageId form."
// @Success 200 {object} model.ImageInfo
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/image/{imageId} [get]
func RestGetImage(c echo.Context) error {
	nsId := c.Param("nsId")
	raw := c.Param("imageId")

	// If the imageKey is an ID, it should be in the format of {providerName}+{regionName}+{cspImageName}

	// Form-style reading first ("+" is a space, as this API has always done), so existing clients get the same answer
	imageKey, err := url.QueryUnescape(strings.ReplaceAll(raw, " ", "+"))
	if err != nil {
		log.Warn().Err(err).Msgf("Failed to URL decode imageKey: %s, using original", raw)
		imageKey = raw
	}
	content, err := resource.GetImage(nsId, imageKey)
	if err != nil && strings.Contains(raw, "+") {
		plusKey := raw
		if c.Request().URL.RawPath != "" { // otherwise the value is already decoded
			if decoded, uerr := url.PathUnescape(raw); uerr == nil {
				plusKey = decoded
			}
		}
		if alt, altErr := resource.GetImage(nsId, plusKey); altErr == nil {
			content, err = alt, nil
		}
	}
	return clientManager.EndRequestWithLog(c, err, content)
}

// RestGetAllImage godoc
// @ID GetAllImage
// @Summary List all images or images' ID
// @Description List all images or images' ID
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(system)
// @Param option query string false "Option" Enums(id)
// @Param filterKey query string false "Field key for filtering (ex:guestOS)"
// @Param filterVal query string false "Field value for filtering (ex: Ubuntu18.04)"
// @Success 200 {object} JSONResult{[DEFAULT]=model.SearchImageResponse,[ID]=model.IdList} "Different return structures by the given option param"
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/image [get]
func RestGetAllImage(c echo.Context) error {
	// This is a dummy function for Swagger.
	return nil
}

// RestDelImage godoc
// @ID DelImage
// @Summary Delete image
// @Description Delete image
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(system)
// @Param imageId path string true "Image ID ({providerName}+{regionName}+{cspImageName})"
// @Success 200 {object} model.SimpleMsg
// @Failure 404 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/image/{imageId} [delete]
func RestDelImage(c echo.Context) error {
	// This is a dummy function for Swagger.
	return nil
}

// RestDelAllImage godoc
// @ID DelAllImage
// @Summary Delete all images
// @Description Delete all images
// @Tags [Infra Resource] Image Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(system)
// @Param match query string false "Delete resources containing matched ID-substring only" default()
// @Success 200 {object} model.ResourceDeleteResults
// @Failure 404 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/image [delete]
func RestDelAllImage(c echo.Context) error {
	// This is a dummy function for Swagger.
	return nil
}

// RestSearchImage godoc
// @ID SearchImage
// @Summary Search image
// @Description Search image
// @Tags [MC-Infra] Infra Provisioning and Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(system)
// @Param customImage query boolean false "Search custom images (snapshots) only" default(false)
// @Param condition body model.SearchImageRequest true "condition"
// @Success 200 {object} model.SearchImageResponse
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/searchImage [post]
func RestSearchImage(c echo.Context) error {

	nsId := c.Param("nsId")

	u := &model.SearchImageRequest{}
	if err := c.Bind(u); err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	// Get customImage query parameter (default: false)
	customImageStr := c.QueryParam("customImage")
	customImage := false
	if customImageStr != "" {
		parsedValue, err := strconv.ParseBool(customImageStr)
		if err == nil {
			customImage = parsedValue
		}
	}

	content, cnt, err := resource.SearchImage(nsId, *u, customImage)

	result := model.SearchImageResponse{}
	result.ImageCount = cnt
	result.ImageList = content
	return clientManager.EndRequestWithLog(c, err, result)
}

// RestSearchImageOptions godoc
// @ID SearchImageOptions
// @Get available image search request options
// @Description Get all available options for image search fields
// @Tags [MC-Infra] Infra Provisioning and Management
// @Accept  json
// @Produce  json
// @Param nsId path string true "Namespace ID" default(system)
// @Success 200 {object} model.SearchImageRequestOptions
// @Failure 404 {object} model.SimpleMsg
// @Failure 500 {object} model.SimpleMsg
// @Param x-request-id header string false "Custom request ID for tracking"
// @Param x-credential-holder header string false "Credential holder ID for selecting which credentials to use (default: system default holder)"
// @Router /ns/{nsId}/resources/searchImageOptions [get]
func RestSearchImageOptions(c echo.Context) error {

	content, err := resource.SearchImageOptions()
	if err != nil {
		return clientManager.EndRequestWithLog(c, err, nil)
	}

	return clientManager.EndRequestWithLog(c, nil, content)
}
