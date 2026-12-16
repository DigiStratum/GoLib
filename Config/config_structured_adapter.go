package config

import "github.com/DigiStratum/GoLib/Data"

type StructuredConfig struct {
	*Config
}

type structuredConfigResolver struct {
	StructuredConfigIfc
}

func (r structuredConfigResolver) DereferenceStringWithCount(str string) (*string, int) {
	return r.DereferenceString(str)
}

func NewStructuredConfig() *StructuredConfig {
	return &StructuredConfig{Config: NewConfig()}
}

func StructuredConfigFromDataValue(value *data.DataValue) *StructuredConfig {
	return &StructuredConfig{Config: FromDataValue(value)}
}

func (r *Config) Structured() *StructuredConfig {
	return &StructuredConfig{Config: r}
}

func (r *StructuredConfig) GetDataValue() *data.DataValue {
	if r == nil || r.Config == nil {
		return nil
	}
	return r.Config.GetDataValue()
}

func (r *StructuredConfig) SetMaxDepth(max int) *StructuredConfig {
	r.Config.SetMaxDepth(max)
	return r
}

func (r *StructuredConfig) SetDelimiters(opener, closer byte) *StructuredConfig {
	r.Config.SetDelimiters(opener, closer)
	return r
}

func (r *StructuredConfig) DereferenceString(str string) (*string, int) {
	return r.Config.DereferenceStringWithCount(str)
}

func (r *StructuredConfig) Dereference(referenceConfigs ...StructuredConfigIfc) int {
	references := make([]structuredStringDereferencer, 0, len(referenceConfigs))
	for _, reference := range referenceConfigs {
		if reference == nil {
			continue
		}
		references = append(references, structuredConfigResolver{reference})
	}
	if len(references) == 0 {
		return r.Config.DereferenceData()
	}
	totalSubs := 0
	for depth := 0; depth < r.Config.refDepthMax; depth++ {
		subs := r.Config.dereferenceStructuredPass(references...)
		totalSubs += subs
		if subs == 0 {
			break
		}
	}
	r.Config.syncHashMapFromDataValue()
	return totalSubs
}

func (r *StructuredConfig) MergeConfig(config StructuredConfigIfc) *StructuredConfig {
	if config != nil {
		r.Config.MergeDataValue(config)
	}
	return r
}

func (r *StructuredConfig) CloneConfig() *StructuredConfig {
	if r == nil || r.Config == nil {
		return NewStructuredConfig()
	}
	return &StructuredConfig{Config: r.Config.CloneConfig()}
}

func (r *StructuredConfig) GetIterator() func() interface{} {
	return r.DataValue.GetIterator()
}

func (r *StructuredConfig) Merge(value data.DataValueIfc) *data.DataValue {
	return r.DataValue.Merge(value)
}

func (r *StructuredConfig) HasAll(selectors ...string) bool {
	return r.DataValue.HasAll(selectors...)
}

func (r *StructuredConfig) GetMissing(selectors ...string) []string {
	return r.DataValue.GetMissing(selectors...)
}

func (r *StructuredConfig) ToJson() string {
	return r.DataValue.ToJson()
}

var _ StructuredConfigIfc = (*StructuredConfig)(nil)
