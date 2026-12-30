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
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"sync"

	"github.com/cloud-barista/cb-tumblebug/src/core/common"
	"github.com/cloud-barista/cb-tumblebug/src/core/model"
	"github.com/cloud-barista/cb-tumblebug/src/kvstore/kvstore"
	"github.com/rs/zerolog/log"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

var assocMutex sync.Mutex

// GetAssociatedObjectCount returns the number of Resource's associated Tumblebug objects
func GetAssociatedObjectCount(nsId string, resourceType string, resourceId string) (int, error) {

	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return -1, err
	}

	err = common.CheckString(resourceId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return -1, err
	}
	check, err := CheckResource(nsId, resourceType, resourceId)

	if !check {
		errString := "The " + resourceType + " " + resourceId + " does not exist."
		err := fmt.Errorf("%s", errString)
		return -1, err
	}

	if err != nil {
		log.Error().Err(err).Msg("")
		return -1, err
	}

	key := common.GenResourceKey(nsId, resourceType, resourceId)

	keyValue, exists, err := kvstore.GetKv(key)
	if err != nil {
		log.Error().Err(err).Msg("")
		return -1, err
	}
	if exists {
		inUseCount := int(gjson.Get(keyValue.Value, "associatedObjectList.#").Int())
		return inUseCount, nil
	}
	errString := "Cannot get " + resourceType + " " + resourceId + "."
	err = fmt.Errorf("%s", errString)
	return -1, err
}

// GetAssociatedObjectList returns the list of Resource's associated Tumblebug objects
func GetAssociatedObjectList(nsId string, resourceType string, resourceId string) ([]string, error) {

	var result []string

	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}

	err = common.CheckString(resourceId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}
	check, err := CheckResource(nsId, resourceType, resourceId)

	if !check {
		errString := "The " + resourceType + " " + resourceId + " does not exist."
		err := fmt.Errorf("%s", errString)
		return nil, err
	}

	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}

	// Image, CustomImage, and Spec are stored in PostgreSQL, not in kvstore.
	// They do not maintain an associatedObjectList in ETCD, so return empty here.
	switch resourceType {
	case model.StrImage, model.StrCustomImage, model.StrSpec:
		return []string{}, nil
	}

	key := common.GenResourceKey(nsId, resourceType, resourceId)

	keyValue, exists, err := kvstore.GetKv(key)
	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}
	if exists {

		type stringList struct {
			AssociatedObjectList []string `json:"associatedObjectList"`
		}
		res := stringList{}
		err = json.Unmarshal([]byte(keyValue.Value), &res)
		if err != nil {
			log.Error().Err(err).Msg("")
			return nil, err
		}
		result = res.AssociatedObjectList

		return result, nil
	}
	errString := "Cannot get " + resourceType + " " + resourceId + "."
	err = fmt.Errorf("%s", errString)
	return nil, err
}

// GetLiveAssociatedObjectList returns associated object keys that still exist in kvstore.
// Dead references are pruned via BatchRemoveFromAssociatedObjectList when pruneDead is true.
func GetLiveAssociatedObjectList(nsId string, resourceType string, resourceId string, pruneDead bool) ([]string, error) {
	assoc, err := GetAssociatedObjectList(nsId, resourceType, resourceId)
	if err != nil {
		return nil, err
	}
	var live []string
	var dead []string
	for _, k := range assoc {
		_, exists, err := kvstore.Get(k)
		if err != nil {
			return nil, fmt.Errorf("failed to verify associated object '%s': %w", k, err)
		}
		if exists {
			live = append(live, k)
		} else {
			dead = append(dead, k)
		}
	}
	if pruneDead && len(dead) > 0 {
		_ = BatchRemoveFromAssociatedObjectList(nsId, resourceType, resourceId, dead)
	}
	return live, nil
}

// UpdateAssociatedObjectList adds or deletes the objectKey (currently, nodeKey) to/from TB object's associatedObjectList
func UpdateAssociatedObjectList(nsId string, resourceType string, resourceId string, cmd string, objectKey string) ([]string, error) {
	err := common.CheckString(nsId)
	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}

	log.Trace().Msg("[Set count] " + resourceType + ", " + resourceId)

	// Leaf lock: only local kvstore RMW and JSON merge inside this critical section.
	assocMutex.Lock()
	defer assocMutex.Unlock()

	key := common.GenResourceKey(nsId, resourceType, resourceId)
	keyValue, exists, err := kvstore.GetKv(key)
	if err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("Cannot get %s %s.", resourceType, resourceId)
	}

	var parsed struct {
		AssociatedObjectList []string `json:"associatedObjectList"`
	}
	if err := json.Unmarshal([]byte(keyValue.Value), &parsed); err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}
	objList := parsed.AssociatedObjectList

	var updatedList []string
	switch cmd {
	case model.StrAdd:
		if slices.Contains(objList, objectKey) {
			return nil, fmt.Errorf("%s is already associated with %s %s.", objectKey, resourceType, resourceId)
		}
		var anyJson map[string]any
		if err := json.Unmarshal([]byte(keyValue.Value), &anyJson); err != nil {
			log.Error().Err(err).Msg("")
			return nil, err
		}
		if anyJson["associatedObjectList"] == nil {
			anyJson["associatedObjectList"] = []string{objectKey}
		} else {
			arrayAsIs := anyJson["associatedObjectList"].([]any)
			anyJson["associatedObjectList"] = append(arrayAsIs, objectKey)
		}
		updatedJson, err := json.Marshal(anyJson)
		if err != nil {
			log.Error().Err(err).Msg("")
			return nil, err
		}
		keyValue.Value = string(updatedJson)
		updatedList = append(slices.Clone(objList), objectKey)
	case model.StrDelete:
		foundIdx := -1
		for k, v := range objList {
			if v == objectKey {
				foundIdx = k
				break
			}
		}
		if foundIdx == -1 {
			return nil, fmt.Errorf("Cannot find the associated object %s.", objectKey)
		}
		keyValue.Value, err = sjson.Delete(keyValue.Value, "associatedObjectList."+strconv.Itoa(foundIdx))
		if err != nil {
			log.Error().Err(err).Msg("")
			return nil, err
		}
		updatedList = append(slices.Clone(objList[:foundIdx]), objList[foundIdx+1:]...)
	default:
		updatedList = objList
	}

	if err = kvstore.Put(key, keyValue.Value); err != nil {
		log.Error().Err(err).Msg("")
		return nil, err
	}
	return updatedList, nil
}

// BatchRemoveFromAssociatedObjectList removes multiple objectKeys from a resource's
// associatedObjectList in a single read-modify-write, avoiding N round-trips for N nodes.
// Keys not present in the list are silently skipped. Returns nil if the resource does not exist.
func BatchRemoveFromAssociatedObjectList(nsId string, resourceType string, resourceId string, objectKeys []string) error {
	if len(objectKeys) == 0 {
		return nil
	}

	assocMutex.Lock()
	defer assocMutex.Unlock()

	key := common.GenResourceKey(nsId, resourceType, resourceId)
	keyValue, exists, err := kvstore.GetKv(key)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	toRemove := make(map[string]struct{}, len(objectKeys))
	for _, k := range objectKeys {
		toRemove[k] = struct{}{}
	}

	var anyJson map[string]any
	if err := json.Unmarshal([]byte(keyValue.Value), &anyJson); err != nil {
		return err
	}

	raw, ok := anyJson["associatedObjectList"]
	if !ok || raw == nil {
		return nil
	}
	existing, ok := raw.([]any)
	if !ok {
		return nil
	}

	filtered := make([]any, 0, len(existing))
	for _, v := range existing {
		s, ok := v.(string)
		if ok {
			if _, remove := toRemove[s]; !remove {
				filtered = append(filtered, v)
			}
		}
	}
	anyJson["associatedObjectList"] = filtered

	updated, err := json.Marshal(anyJson)
	if err != nil {
		return err
	}
	return kvstore.Put(key, string(updated))
}

// BatchAddToAssociatedObjectList adds multiple objectKeys to a resource's
// associatedObjectList in a single read-modify-write, avoiding N round-trips for N nodes.
// Duplicate keys are skipped. Returns nil if the resource does not exist.
func BatchAddToAssociatedObjectList(nsId string, resourceType string, resourceId string, objectKeys []string) error {
	if len(objectKeys) == 0 {
		return nil
	}

	assocMutex.Lock()
	defer assocMutex.Unlock()

	key := common.GenResourceKey(nsId, resourceType, resourceId)
	keyValue, exists, err := kvstore.GetKv(key)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	var anyJson map[string]any
	if err := json.Unmarshal([]byte(keyValue.Value), &anyJson); err != nil {
		return err
	}

	existingSet := make(map[string]struct{})
	existingSlice := make([]any, 0)
	if raw, ok := anyJson["associatedObjectList"]; ok && raw != nil {
		if arr, ok := raw.([]any); ok {
			existingSlice = arr
			for _, v := range arr {
				if s, ok := v.(string); ok {
					existingSet[s] = struct{}{}
				}
			}
		}
	}

	changed := false
	for _, k := range objectKeys {
		if k == "" {
			continue
		}
		if _, exists := existingSet[k]; !exists {
			existingSet[k] = struct{}{}
			existingSlice = append(existingSlice, k)
			changed = true
		}
	}

	if !changed {
		return nil
	}

	anyJson["associatedObjectList"] = existingSlice
	updated, err := json.Marshal(anyJson)
	if err != nil {
		return err
	}
	return kvstore.Put(key, string(updated))
}


// preserveAssociatedObjectList carries the stored associatedObjectList over into the
// value about to be written, so a whole-object write cannot drop associations.
func preserveAssociatedObjectList(storedValue string, newValue []byte) []byte {
	var stored map[string]any
	if err := json.Unmarshal([]byte(storedValue), &stored); err != nil {
		return newValue
	}
	assoc, ok := stored["associatedObjectList"]
	if !ok {
		return newValue
	}
	var updated map[string]any
	if err := json.Unmarshal(newValue, &updated); err != nil {
		return newValue
	}
	updated["associatedObjectList"] = assoc
	merged, err := json.Marshal(updated)
	if err != nil {
		return newValue
	}
	return merged
}

