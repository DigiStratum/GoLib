package transcoder

import (
	"errors"
	"strings"
	"testing"

	. "github.com/DigiStratum/GoLib/Testing"
)

func TestThat_Transcoder_NewTranscoder_ReturnsNewTranscoder_WithUnknownEncodingScheme(t *testing.T) {
	// Setup
	sut := NewTranscoder()

	// Verify
	ExpectNonNil(sut, t)
}

func TestThat_Transcoder_Encode_ReturnsError_WithNoEncoderSet(t *testing.T) {
	// Setup
	sut := NewTranscoder()
	expected := "bogus"

	// Test
	actual, err := sut.Encode(&expected)

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_Transcoder_Encode_ReturnsEncodedString_WithEncoderSet(t *testing.T) {
	// Setup
	sut := NewTranscoder()
	sut.SetEncoderScheme(&MockEncodingScheme{GoUpper: true})
	expected := "bogus"

	// Test
	actual, err := sut.Encode(&expected)

	// Verify
	ExpectNoError(err, t)
	ExpectNonNil(actual, t)
	ExpectString("BOGUS", *actual, t)
}

func TestTranscoderEncodeDecodePropagateEncodingErrors(t *testing.T) {
	expectedError := errors.New("encoding failed")
	source := "value"

	encodeFailures := []*MockEncodingScheme{
		{SetDecodedError: expectedError},
		{GetEncodedError: expectedError},
	}
	for _, scheme := range encodeFailures {
		transcoder := NewTranscoder()
		transcoder.SetEncoderScheme(scheme)
		if value, err := transcoder.Encode(&source); !errors.Is(err, expectedError) || value != nil {
			t.Fatalf("Encode() = (%v, %v), want nil and the scheme error", value, err)
		}
	}

	decodeFailures := []*MockEncodingScheme{
		{SetEncodedError: expectedError},
		{GetDecodedError: expectedError},
	}
	for _, scheme := range decodeFailures {
		transcoder := NewTranscoder()
		transcoder.SetDecoderScheme(scheme)
		if value, err := transcoder.Decode(&source); !errors.Is(err, expectedError) || value != nil {
			t.Fatalf("Decode() = (%v, %v), want nil and the scheme error", value, err)
		}
	}
}

func TestTranscoderTranscodePropagatesErrorsFromEachSchemeStage(t *testing.T) {
	expectedError := errors.New("transcoding failed")
	source := "value"
	tests := []struct {
		name    string
		encoder *MockEncodingScheme
		decoder *MockEncodingScheme
	}{
		{name: "decode input", encoder: &MockEncodingScheme{}, decoder: &MockEncodingScheme{SetEncodedError: expectedError}},
		{name: "read decoded value", encoder: &MockEncodingScheme{}, decoder: &MockEncodingScheme{GetDecodedError: expectedError}},
		{name: "encode decoded value", encoder: &MockEncodingScheme{SetDecodedError: expectedError}, decoder: &MockEncodingScheme{}},
		{name: "read encoded value", encoder: &MockEncodingScheme{GetEncodedError: expectedError}, decoder: &MockEncodingScheme{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			transcoder := NewTranscoder()
			transcoder.SetEncoderScheme(test.encoder)
			transcoder.SetDecoderScheme(test.decoder)
			if value, err := transcoder.Transcode(&source); !errors.Is(err, expectedError) || value != nil {
				t.Fatalf("Transcode() = (%v, %v), want nil and the scheme error", value, err)
			}
		})
	}
}

func TestThat_Transcoder_Decode_ReturnsError_WithNoDecoderSet(t *testing.T) {
	// Setup
	sut := NewTranscoder()
	expected := "BOGUS"

	// Test
	actual, err := sut.Decode(&expected)

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_Transcoder_Decode_ReturnsDecodedString_WithDecoderSet(t *testing.T) {
	// Setup
	sut := NewTranscoder()
	sut.SetDecoderScheme(&MockEncodingScheme{GoUpper: true})
	expected := "BOGUS"

	// Test
	actual, err := sut.Decode(&expected)

	// Verify
	ExpectNoError(err, t)
	ExpectNonNil(actual, t)
	ExpectString("bogus", *actual, t)
}

func TestThat_Transcoder_Transcode_ReturnsError_WithNoDecoderSet(t *testing.T) {
	// Setup
	sut := NewTranscoder()
	sut.SetEncoderScheme(&MockEncodingScheme{GoUpper: true})
	expected := "BOGUS"

	// Test
	actual, err := sut.Transcode(&expected)

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_Transcoder_Transcode_ReturnsError_WithNoEncoderSet(t *testing.T) {
	// Setup
	sut := NewTranscoder()
	sut.SetDecoderScheme(&MockEncodingScheme{GoUpper: true})
	expected := "BOGUS"

	// Test
	actual, err := sut.Transcode(&expected)

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_Transcoder_Transcode_ReturnsTranscodedString_WithGoodEncodingSchemes(t *testing.T) {
	// Setup
	sut := NewTranscoder()
	// A little counter intuitice, but the decoder goes from A -> a and encoder goes from a -> A
	// therefore a full transcode goes from A -> a -> A
	sut.SetDecoderScheme(&MockEncodingScheme{GoUpper: true})
	sut.SetEncoderScheme(&MockEncodingScheme{GoUpper: true})
	expected := "BOGUS"

	// Test
	actual, err := sut.Transcode(&expected)

	// Verify
	ExpectNoError(err, t)
	ExpectString(expected, *actual, t)
}

type MockEncodingScheme struct {
	GoUpper          bool
	encoded, decoded *string
	SetEncodedError  error
	GetEncodedError  error
	SetDecodedError  error
	GetDecodedError  error
}

func (r *MockEncodingScheme) GetName() string {
	return "mockencodingscheme"
}

func (r *MockEncodingScheme) SetEncodedValue(source *string) error {
	if r.SetEncodedError != nil {
		return r.SetEncodedError
	}
	r.encoded = source
	return nil
}

func (r *MockEncodingScheme) GetEncodedValue() (*string, error) {
	if r.GetEncodedError != nil {
		return nil, r.GetEncodedError
	}
	if nil == r.encoded {
		var encoded string
		if r.GoUpper {
			encoded = strings.ToUpper(*r.decoded)
		} else {
			encoded = strings.ToLower(*r.decoded)
		}
		r.encoded = &encoded
	}
	return r.encoded, nil
}

func (r *MockEncodingScheme) SetDecodedValue(source *string) error {
	if r.SetDecodedError != nil {
		return r.SetDecodedError
	}
	r.decoded = source
	return nil
}

func (r *MockEncodingScheme) GetDecodedValue() (*string, error) {
	if r.GetDecodedError != nil {
		return nil, r.GetDecodedError
	}
	if nil == r.decoded {
		var decoded string
		if r.GoUpper {
			decoded = strings.ToLower(*r.encoded)
		} else {
			decoded = strings.ToUpper(*r.encoded)
		}
		r.decoded = &decoded
	}
	return r.decoded, nil
}
