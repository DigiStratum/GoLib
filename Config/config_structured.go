package config

import (
	"fmt"
	"strings"

	"github.com/DigiStratum/GoLib/Data"
)

func (r *Config) SetMaxDepth(max int) *Config {
	r.refDepthMax = max
	return r
}

func (r *Config) SetDelimiters(opener, closer byte) *Config {
	r.refDelimOpener = opener
	r.refDelimCloser = closer
	return r
}

func (r *Config) CloneConfig() *Config {
	if r == nil {
		return nil
	}
	clone := NewConfig()
	if r.HashMap != nil {
		clone.HashMap = r.HashMap.Copy()
	}
	if r.DataValue != nil {
		clone.DataValue = r.DataValue.Clone()
	}
	clone.refDepthMax = r.refDepthMax
	clone.refDelimOpener = r.refDelimOpener
	clone.refDelimCloser = r.refDelimCloser
	return clone
}

func (r *Config) MergeDataValue(value data.DataValueIfc) *Config {
	if r != nil {
		r.mergeDataValueValue(value)
	}
	return r
}

func (r *Config) DereferenceStringWithCount(str string) (*string, int) {
	if r == nil {
		return &str, 0
	}
	selectors, err := r.getReferenceSelectorsFromString(str)
	if err != nil {
		return &str, 0
	}

	subs := 0
	for _, selector := range selectors {
		value := r.selectConfigValue(selector)
		if value == nil {
			continue
		}
		reference := fmt.Sprintf("%c%s%c", r.refDelimOpener, selector, r.refDelimCloser)
		str = strings.ReplaceAll(str, reference, value.ToString())
		subs++
	}
	str, envSubs := dereferenceEnvironmentVariablesWithCount(str)
	return &str, subs + envSubs
}

func (r *Config) DereferenceData(referenceConfigs ...*Config) int {
	if r == nil {
		return 0
	}
	references := make([]structuredStringDereferencer, 0, len(referenceConfigs))
	for _, reference := range referenceConfigs {
		if reference != nil {
			references = append(references, reference)
		}
	}
	if len(references) == 0 {
		references = append(references, r)
	}

	totalSubs := 0
	for depth := 0; depth < r.refDepthMax; depth++ {
		subs := r.dereferenceStructuredPass(references...)
		totalSubs += subs
		if subs == 0 {
			break
		}
	}
	r.syncHashMapFromDataValue()
	return totalSubs
}

func (r *Config) selectConfigValue(selector string) *data.DataValue {
	if r.DataValue == nil {
		return nil
	}
	if value := r.topLevelDataValue(selector); value != nil {
		return value
	}
	return r.DataValue.Select(selector)
}

type structuredStringDereferencer interface {
	DereferenceStringWithCount(str string) (*string, int)
}

func (r *Config) dereferenceStructuredPass(referenceConfigs ...structuredStringDereferencer) int {
	if r.DataValue == nil {
		return 0
	}
	subs := 0
	for _, referenceConfig := range referenceConfigs {
		if referenceConfig == nil {
			referenceConfig = r
		}
		switch r.DataValue.GetType() {
		case data.DATA_TYPE_OBJECT:
			iterator := r.DataValue.GetIterator()
			for item := iterator(); item != nil; item = iterator() {
				pair, ok := item.(data.KeyValuePair)
				if !ok || !pair.Value.IsString() {
					continue
				}
				value, count := r.dereferenceStructuredValue(pair.Value.GetString(), referenceConfig)
				if count == 0 || value == nil {
					continue
				}
				r.DataValue.SetObjectProperty(pair.Key, data.NewString(*value))
				subs += count
			}
		case data.DATA_TYPE_ARRAY:
			iterator := r.DataValue.GetIterator()
			for item := iterator(); item != nil; item = iterator() {
				pair, ok := item.(data.IndexValuePair)
				if !ok || !pair.Value.IsString() {
					continue
				}
				value, count := r.dereferenceStructuredValue(pair.Value.GetString(), referenceConfig)
				if count == 0 || value == nil {
					continue
				}
				r.DataValue.ReplaceArrayValue(pair.Index, data.NewString(*value))
				subs += count
			}
		}
	}
	return subs
}

func (r *Config) dereferenceStructuredValue(value string, referenceConfig structuredStringDereferencer) (*string, int) {
	result, subs := referenceConfig.DereferenceStringWithCount(value)
	if result == nil || *result == value || subs == 0 {
		result, subs = r.DereferenceStringWithCount(value)
		if result == nil || *result == value || subs == 0 {
			return nil, 0
		}
	}
	return result, subs
}

func (r *Config) getReferenceSelectorsFromString(str string) ([]string, error) {
	selectors := make([]string, 0)
	inSelector := false
	var selector strings.Builder
	for _, character := range str {
		if character == rune(r.refDelimOpener) || character == rune(r.refDelimCloser) {
			if inSelector && character == rune(r.refDelimCloser) {
				selectors = append(selectors, selector.String())
				inSelector = false
			} else if !inSelector && character == rune(r.refDelimOpener) {
				selector.Reset()
				inSelector = true
			}
		} else if inSelector {
			selector.WriteRune(character)
		}
	}
	if inSelector {
		return selectors, fmt.Errorf("unmatched selector delimiter in string %q", str)
	}
	return selectors, nil
}
