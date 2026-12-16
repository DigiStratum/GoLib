// DigiStratum GoLib - Config
package config

/*

This Config class extends a HashMap with structured DataValue support, while retaining the
string-key helpers used by existing GoLib integrations. Configuration data can be loaded from JSON,
merged, and dereferenced across objects, arrays, and other Config values.

JSON Config data may only be in the form of an object with named properties with string values. We
generally pass around JSON strings as a pointer whenever we can to avoid copying potentially large
JSON strings unnecessarily. As long as we are in a trusted code/library scope, this is fine; when
we get into an untrusted code/library scope, we must revert to pass by value as needed to prevent
unauthorized tampering.

Note that there is support for "dereferencing" values lurking within. If a value has a special
notation "%key%" and we call one of the Dereference member functions, if there is a matching key
within the available Config data, then the value of that matching key will replace the "%key%"
reference. Values can also use "$ENVNAME$" to substitute a matching environment variable; if no
such variable exists, the token is left unchanged. This is recursive up to a depth of
MAX_REFERENCE_DEPTH defined below. If there is no match on a config key, then no substitution is
performed. There are some neat tricks with composition of Config collections that can
DereferenceConfig() against eachother so that we can make references across Configs.

In addition to the explicit imports below, we use the following classes from this same package:
 * HashMap
 * Json

TODO:
 * Add support for non-string values, including nested objects, to break name=value pair limits
 * Add "configurator" Interface/boilerplate implementation(s) to fetch Config from various sources
 * Allow override for MAX_REFERENCE_DEPTH and reduce the default. By a lot.
*/

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/DigiStratum/GoLib/Data"
	"github.com/DigiStratum/GoLib/Data/hashmap"
)

// Prevent runaway processes with absurd boundaries with an absolute maximum on loop count
const MAX_REFERENCE_DEPTH = 100
const MAX_CONFIG_VALUE_LEN = 1024
const DEFAULT_CONFIG_REFERENCE_DEPTH = 10
const DEFAULT_CONFIG_REFERENCE_DELIMITER_OPENER byte = '%'
const DEFAULT_CONFIG_REFERENCE_DELIMITER_CLOSER byte = '%'

type ConfigIfc interface {
	// ref: https://www.geeksforgeeks.org/embedding-interfaces-in-golang/
	hashmap.HashMapIfc
	MergeConfig(mergeCfg ConfigIfc) *Config
	GetSubsetConfig(prefix string) *Config
	GetSubsetKeys(keys *[]string) *Config
	GetInverseSubsetConfig(prefix string) *Config
	DereferenceString(str string) *string
	Dereference(referenceConfig ConfigIfc) int
	DereferenceAll(referenceConfigs ...ConfigIfc) int
	DereferenceLoop(maxLoops int, referenceConfig ConfigIfc) bool

	//Validate(required, optional *[]string) *Config
}

type StructuredConfigIfc interface {
	data.DataValueIfc
	GetDataValue() *data.DataValue
	SetMaxDepth(max int) *StructuredConfig
	SetDelimiters(opener, closer byte) *StructuredConfig
	DereferenceString(str string) (*string, int)
	Dereference(referenceConfigs ...StructuredConfigIfc) int
	MergeConfig(config StructuredConfigIfc) *StructuredConfig
	CloneConfig() *StructuredConfig
}

// Config embeds a HashMap so that we can extend it
type Config struct {
	*hashmap.HashMap
	*data.DataValue

	refDepthMax    int
	refDelimOpener byte
	refDelimCloser byte
}

// Factory Functions
func NewConfig() *Config {
	return &Config{
		HashMap:        hashmap.NewHashMap(),
		DataValue:      data.NewDataValue(),
		refDepthMax:    DEFAULT_CONFIG_REFERENCE_DEPTH,
		refDelimOpener: DEFAULT_CONFIG_REFERENCE_DELIMITER_OPENER,
		refDelimCloser: DEFAULT_CONFIG_REFERENCE_DELIMITER_CLOSER,
	}
}

// -------------------------------------------------------------------------------------------------
// ConfigIfc Public Interface
// -------------------------------------------------------------------------------------------------

// Merge configuration data
func (r *Config) MergeConfig(mergeCfg ConfigIfc) *Config {
	if r == nil || mergeCfg == nil {
		return r
	}
	r.HashMap.Merge(mergeCfg)
	r.mergeDataValue(mergeCfg)
	return r
}

// Get configuration datum whose keys begin with the prefix...
// We also strip the prefix off leaving just the interesting parts
func (r Config) GetSubsetConfig(prefix string) *Config {
	return r.getSubset(prefix, true)
}

// Get configuration datum matching the specified keys, returned as a new Config pointer
func (r Config) GetSubsetKeys(keys *[]string) *Config {
	return r.subsetKeys(keys)
}

// Get configuration datum whose keys DO NOT begin with the prefix...
// We also strip the prefix off leaving just the interesting parts
func (r Config) GetInverseSubsetConfig(prefix string) *Config {
	return r.getSubset(prefix, false)
}

// Dereference any %key% references to our own keys and $NAME$ references to
// environment variables in the supplied string.
// returns dereferenced string
func (r Config) DereferenceString(str string) *string {
	keys, err := r.getReferenceKeysFromString(str)
	if nil != err {
		// TODO: Log the error or pass it back to the caller
		return nil
	}
	for _, key := range keys {
		value := r.Get(key)
		if nil == value {
			continue
		}

		ref := fmt.Sprintf("%%%s%%", key)
		str = strings.Replace(str, ref, *value, -1)
	}
	str = dereferenceEnvironmentVariables(str)
	return &str
}

// Dereference any values we have that %reference% keys in the referenceConfig
// returns count of references substituted
func (r *Config) Dereference(referenceConfig ConfigIfc) int {
	if nil == r {
		return 0
	}
	// If no referenceConfig is specified, just dereference against ourselves
	if nil == referenceConfig {
		return r.Dereference(r)
	}
	subs := 0
	// For each of our key/value pairs...
	it := r.HashMap.GetIterator()
	for kvpi := it(); nil != kvpi; kvpi = it() {
		kvp, ok := kvpi.(*hashmap.KeyValuePair)
		if !ok {
			continue
		} // TODO: Error/Warning warranted?
		tstr := referenceConfig.DereferenceString(kvp.Value)
		// Nothing to do if nothing was done...
		if (nil == tstr) || (kvp.Value == *tstr) {
			continue
		}
		r.Set(kvp.Key, *tstr)
		subs++
	}
	return subs
}

// Dereference against a list of other referenceConfigs
func (r *Config) DereferenceAll(referenceConfigs ...ConfigIfc) int {
	// If no reference Configs provided, just self-Dereference
	if 0 == len(referenceConfigs) {
		return r.Dereference(r)
	}
	subs := 0
	for _, referenceConfig := range referenceConfigs {
		res := r.Dereference(referenceConfig)
		subs += res
	}
	return subs
}

// Dereference until result comes back 0 or maxLoops iterations are completed
// Returns true if fully dereferenced, false, if more refereces may be hiding
func (r *Config) DereferenceLoop(maxLoops int, referenceConfig ConfigIfc) bool {
	localMax := maxLoops
	if localMax > MAX_REFERENCE_DEPTH {
		localMax = MAX_REFERENCE_DEPTH
	}
	totalSubs := 0
	for loop := 0; loop < localMax; loop++ {
		subs := r.Dereference(referenceConfig)
		totalSubs += subs
		if subs == 0 {
			return totalSubs > 0
		}
	}
	// TODO: Figure out if new/additional references show up as a result
	// of dereferencing, otherwise, we can't be sure, so return false
	return false
}

/*
// FIXME: The idea of Validation is a good one, however this was just doing a bunch of data handling
//        and returning no useful result; revisit!

func (r *Config) Validate(required, optional *[]string) *Config {
	// TODO: Make and use a new library of string sets since all we are interested in is the keys, not values
	// Of the required keys, what do we actually have?
	requiredSubset := r.HashMap.GetSubset(required)
	requiredKeys := requiredSubset.GetKeys()

	// Of the optional keys, how many do we actually have?
	optionalSubset := r.HashMap.GetSubset(optional)
	optionalKeys := optionalSubset.GetKeys()

	// If there are extra keys remaining after removing required + optional...
	extraKeys := r.Copy().DropSet(required).DropSet(optional).GetKeys()

	return r
}
*/

// -------------------------------------------------------------------------------------------------
// Config Private Interface
// -------------------------------------------------------------------------------------------------

// Get configuration datum whose keys Do/Don't begin with the prefix...
// Return the matches if keepMatches, else return the NON-matches
func (r Config) getSubset(prefix string, keepMatches bool) *Config {
	res := NewConfig()
	for _, key := range r.GetKeys() {
		matches := strings.HasPrefix(key, prefix)
		if matches {
			if !keepMatches {
				continue
			}
			resKey := key[len(prefix):]
			res.setSubsetValue(resKey, r.topLevelDataValue(key))
			if value := r.HashMap.Get(key); value != nil {
				res.Set(resKey, *value)
			}
		} else {
			if keepMatches {
				continue
			}
			res.setSubsetValue(key, r.topLevelDataValue(key))
			if value := r.HashMap.Get(key); value != nil {
				res.Set(key, *value)
			}
		}
	}
	return res
}

func (r Config) getReferenceKeysFromString(str string) ([]string, error) {
	runes := []rune(str)
	keys := make([]string, 0)
	inKey := false
	var keyRunes []rune
	for i := 0; i < len(runes); i++ {
		// Marker!
		if runes[i] == '%' {
			// If we're working on a key...
			if inKey {
				// This is the end!
				key := string(keyRunes)
				keys = append(keys, key)
				inKey = false
			} else {
				// This is the beginning!
				keyRunes = make([]rune, 0)
				inKey = true
			}
		} else {
			// If we're working on a key...
			if inKey {
				// Add this rune to it
				keyRunes = append(keyRunes, runes[i])
			}
		}
	}
	var err error
	if inKey {
		err = fmt.Errorf("Unmatched reference key marker in string '%s'", str)
	}
	return keys, err
}

func dereferenceEnvironmentVariables(str string) string {
	result, _ := dereferenceEnvironmentVariablesWithCount(str)
	return result
}

func dereferenceEnvironmentVariablesWithCount(str string) (string, int) {
	limit := 0
	for position := 0; position < MAX_CONFIG_VALUE_LEN && limit < len(str); position++ {
		_, size := utf8.DecodeRuneInString(str[limit:])
		limit += size
	}
	prefix := str[:limit]
	remainder := str[limit:]

	if !strings.ContainsRune(prefix, '$') {
		return str, 0
	}

	var result strings.Builder
	subs := 0
	for {
		start := strings.IndexByte(prefix, '$')
		if start < 0 {
			result.WriteString(prefix)
			break
		}

		endOffset := strings.IndexByte(prefix[start+1:], '$')
		if endOffset < 0 {
			result.WriteString(prefix)
			break
		}

		end := start + 1 + endOffset
		result.WriteString(prefix[:start])
		name := prefix[start+1 : end]
		if envValue, ok := os.LookupEnv(name); ok {
			result.WriteString(envValue)
			subs++
		} else {
			result.WriteString(prefix[start : end+1])
		}
		prefix = prefix[end+1:]
	}
	result.WriteString(remainder)
	return result.String(), subs
}
