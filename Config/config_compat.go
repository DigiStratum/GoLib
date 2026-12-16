package config

import (
	"fmt"
	"strconv"

	"github.com/DigiStratum/GoLib/Data"
	"github.com/DigiStratum/GoLib/Data/hashmap"
	datajson "github.com/DigiStratum/GoLib/Data/json"
)

func FromDataValue(value *data.DataValue) *Config {
	config := NewConfig()
	if value == nil {
		return config
	}
	config.DataValue = value.Clone()
	config.syncHashMapFromDataValue()
	return config
}

func (r *Config) GetDataValue() *data.DataValue {
	if r == nil {
		return nil
	}
	return r.DataValue
}

func (r *Config) Set(key, value string) {
	if r == nil {
		return
	}
	r.HashMap.Set(key, value)
	r.setDataValueString(key, value)
}

func (r *Config) Get(key string) *string {
	if r == nil {
		return nil
	}
	if value := r.HashMap.Get(key); value != nil {
		return value
	}
	value := r.selectConfigDataValue(key)
	if value == nil || !value.IsString() {
		return nil
	}
	text := value.GetString()
	return &text
}

func (r *Config) GetInt64(key string) *int64 {
	if r == nil {
		return nil
	}
	if value := r.HashMap.GetInt64(key); value != nil {
		return value
	}
	value := r.selectConfigDataValue(key)
	if value == nil {
		return nil
	}
	if value.IsInteger() {
		integer := value.GetInteger()
		return &integer
	}
	if value.IsString() {
		integer, err := strconv.ParseInt(value.GetString(), 0, 64)
		if err == nil {
			return &integer
		}
	}
	return nil
}

func (r *Config) GetBool(key string) bool {
	if r == nil {
		return false
	}
	if r.HashMap.Has(key) {
		return r.HashMap.GetBool(key)
	}
	value := r.selectConfigDataValue(key)
	if value == nil {
		return false
	}
	if value.IsBoolean() {
		return value.GetBoolean()
	}
	if value.IsInteger() {
		return value.GetInteger() != 0
	}
	if value.IsString() {
		scratch := hashmap.NewHashMap()
		scratch.Set(key, value.GetString())
		return scratch.GetBool(key)
	}
	return false
}

func (r *Config) Has(key string) bool {
	if r == nil {
		return false
	}
	return r.HashMap.Has(key) || r.selectConfigDataValue(key) != nil
}

func (r *Config) HasAll(keys ...string) bool {
	for _, key := range keys {
		if !r.Has(key) {
			return false
		}
	}
	return true
}

func (r *Config) GetKeys() []string {
	if r == nil {
		return nil
	}
	if r.DataValue != nil && r.DataValue.IsObject() {
		return r.DataValue.GetObjectProperties()
	}
	return r.HashMap.GetKeys()
}

func (r *Config) Size() int {
	if r == nil {
		return 0
	}
	if r.DataValue != nil && r.DataValue.IsObject() {
		return len(r.DataValue.GetObjectProperties())
	}
	return r.HashMap.Size()
}

func (r *Config) IsEmpty() bool {
	return r.Size() == 0
}

func (r *Config) GetMissing(keys *[]string) *[]string {
	missing := make([]string, 0)
	if keys != nil {
		for _, key := range *keys {
			if !r.Has(key) {
				missing = append(missing, key)
			}
		}
	}
	return &missing
}

func (r *Config) GetIterator() func() interface{} {
	if r == nil || r.HashMap == nil {
		return func() interface{} { return nil }
	}
	return r.HashMap.GetIterator()
}

func (r *Config) Merge(source hashmap.HashMapIfc) {
	if r == nil || source == nil {
		return
	}
	r.HashMap.Merge(source)
	if config, ok := source.(*Config); ok {
		r.mergeDataValueValue(config.DataValue)
		return
	}
	for _, key := range source.GetKeys() {
		if value := source.Get(key); value != nil {
			r.setDataValueString(key, *value)
		}
	}
}

func (r *Config) Drop(key string) *hashmap.HashMap {
	if r == nil {
		return nil
	}
	r.HashMap.Drop(key)
	if r.DataValue != nil && r.DataValue.IsObject() {
		r.DataValue.DropObjectProperty(key)
	}
	return r.HashMap
}

func (r *Config) DropSet(keys *[]string) *hashmap.HashMap {
	if keys == nil {
		if r == nil {
			return nil
		}
		return r.HashMap
	}
	for _, key := range *keys {
		r.Drop(key)
	}
	if r == nil {
		return nil
	}
	return r.HashMap
}

func (r *Config) DropAll() {
	if r == nil {
		return
	}
	r.HashMap.DropAll()
	r.DataValue = data.NewDataValue()
}

func (r *Config) ToJson() (*string, error) {
	if r == nil || r.HashMap == nil {
		return nil, fmt.Errorf("nil receiver, nothing to serialize")
	}
	return r.HashMap.ToJson()
}

func (r *Config) LoadFromJsonString(jsonString *string) error {
	if r == nil {
		return fmt.Errorf("nil receiver, nothing to load")
	}
	value, err := datajson.NewJson(jsonString).ToDataValue()
	if err != nil {
		return err
	}
	r.DataValue = value
	r.HashMap.DropAll()
	r.syncHashMapFromDataValue()
	return nil
}

func (r *Config) LoadFromJsonFile(path string) error {
	if r == nil {
		return fmt.Errorf("nil receiver, nothing to load")
	}
	value, err := datajson.NewJsonFromFile(path).ToDataValue()
	if err != nil {
		return err
	}
	r.DataValue = value
	r.HashMap.DropAll()
	r.syncHashMapFromDataValue()
	return nil
}

func (r *Config) setDataValueString(key, value string) {
	if r.DataValue == nil {
		r.DataValue = data.NewDataValue()
	}
	if !r.DataValue.IsValid() {
		r.DataValue.PrepareObject()
	}
	if r.DataValue.IsObject() {
		r.DataValue.SetObjectProperty(key, data.NewString(value))
	}
}

func (r *Config) setSubsetValue(key string, value *data.DataValue) {
	if r == nil || value == nil {
		return
	}
	if r.DataValue == nil {
		r.DataValue = data.NewDataValue()
	}
	if !r.DataValue.IsValid() {
		r.DataValue.PrepareObject()
	}
	if r.DataValue.IsObject() {
		r.DataValue.SetObjectProperty(key, value.Clone())
	}
}

func (r Config) subsetKeys(keys *[]string) *Config {
	result := NewConfig()
	if keys == nil {
		return result
	}
	for _, key := range *keys {
		result.setSubsetValue(key, r.topLevelDataValue(key))
		if value := r.HashMap.Get(key); value != nil {
			result.Set(key, *value)
		}
	}
	return result
}

func (r *Config) topLevelDataValue(key string) *data.DataValue {
	if r == nil || r.DataValue == nil || !r.DataValue.IsObject() {
		return nil
	}
	return r.DataValue.GetObjectProperty(key)
}

func (r *Config) selectConfigDataValue(selector string) *data.DataValue {
	if value := r.topLevelDataValue(selector); value != nil {
		return value
	}
	if r == nil || r.DataValue == nil {
		return nil
	}
	return r.DataValue.Select(selector)
}

func (r *Config) syncHashMapFromDataValue() {
	if r == nil || r.HashMap == nil || r.DataValue == nil || !r.DataValue.IsObject() {
		return
	}
	r.HashMap.DropAll()
	for _, key := range r.DataValue.GetObjectProperties() {
		value := r.DataValue.GetObjectProperty(key)
		if value != nil && value.IsString() {
			r.HashMap.Set(key, value.GetString())
		}
	}
}

func (r *Config) mergeDataValue(value ConfigIfc) {
	if value == nil {
		return
	}
	if source, ok := value.(*Config); ok {
		r.mergeDataValueValue(source.DataValue)
		return
	}
	for _, key := range value.GetKeys() {
		if entry := value.Get(key); entry != nil {
			r.setDataValueString(key, *entry)
		}
	}
}

func (r *Config) mergeDataValueValue(value data.DataValueIfc) {
	value = normalizeDataValue(value)
	if r == nil || value == nil || !value.IsValid() {
		return
	}
	if r.DataValue == nil || !r.DataValue.IsValid() {
		r.DataValue = value.Clone()
	} else {
		r.DataValue.Merge(value)
	}
	if r.DataValue.GetError() == nil {
		r.syncHashMapFromDataValue()
	}
}
