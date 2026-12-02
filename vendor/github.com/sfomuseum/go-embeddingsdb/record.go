package embeddingsdb

import (
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/sfomuseum/go-embeddingsdb/oembeddings"
)

// Record defines a struct containing properties associated with individual records stored in an embeddings database.
type Record struct {
	// Provider is the name (or context) of the provider responsible for DepictionId.
	Provider string `json:"provider" parquet:"provider,dict,zstd"`
	// DepictionId is the unique identifier for the depiction for which embeddings have been generated.
	DepictionId string `json:"depiction_id" parquet:"depiction_id,dict,zstd"`
	// SubjectId is the unique identifier associated with the record that DepictionId depicts.
	SubjectId string `json:"subject_id" parquet:"subject_id,dict,zstd"`
	// Model is the label for the model used to generate embeddings for DepictionId.
	Model string `json:"model" parquet:"model,dict,zstd"`
	// Embeddings are the embeddings generated for DepictionId using Model.
	Embeddings []float32 `json:"embeddings" parquet:"embeddings,plain,list"` // Note the 'plain,list'. This is important in order to prevent DLBA which makes DuckDB sad.
	// Created is the Unix timestamp when Embeddings were generated.
	Created int64 `json:"created" parquet:"created"`
	// Attributes is an arbitrary map of key-value properties associated with the embeddings. Record attributes
	// are encouraged to include the required [OEmbeddings] fields but this is not a requirement.
	Attributes map[string]string `json:"attributes" parquet:"attributes"`
}

// Key returns the string "{PROVIDER}-{DEPICTION_ID}-{MODEL}" identifying 'r'.
func (r *Record) Key() string {
	return fmt.Sprintf("%s-%s-%s", r.Provider, r.DepictionId, r.Model)
}

// MarshalCanonical returns the stable JSON encoding of 'r' used for hashing and signing.
// Map keys are sorted and the options reproduce the bytes produced by encoding/json (v1),
// which existing record signatures were derived from: nil slices and maps are encoded
// as null, and <, >, &, U+2028 and U+2029 are escaped.
func (r *Record) MarshalCanonical() ([]byte, error) {

	return json.Marshal(r,
		json.Deterministic(true),
		json.FormatNilSliceAsNull(true),
		json.FormatNilMapAsNull(true),
		jsontext.EscapeForHTML(true),
		jsontext.EscapeForJS(true),
		jsontext.AllowInvalidUTF8(true),
	)
}

// Hash returns the hex-encoded SHA256 hash of the canonical JSON encoding of 'r' (see [Record.MarshalCanonical]).
func (r *Record) Hash() (string, error) {

	enc_r, err := r.MarshalCanonical()

	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(enc_r)
	return fmt.Sprintf("%x", sum), nil
}

// Signature returns a new [Signature] instance for 'r' containing the hash of 'r' and 'record_sig' as its
// record signature. It returns an error if 'record_sig' is empty.
func (r *Record) Signature(record_sig []byte) (*Signature, error) {

	if record_sig == nil {
		return nil, fmt.Errorf("Missing record signature")
	}

	if len(record_sig) == 0 {
		return nil, fmt.Errorf("Missing record signature")
	}

	// Validate armor syntax here?

	record_hash, err := r.Hash()

	if err != nil {
		return nil, err
	}

	sig := &Signature{
		Provider:        r.Provider,
		Model:           r.Model,
		DepictionId:     r.DepictionId,
		RecordHash:      record_hash,
		RecordSignature: string(record_sig),
	}

	return sig, nil
}

// OEmbeddings derives an [oembeddings.OEmbeddings] instance from the attributes in 'r'.
func (r *Record) OEmbeddings() (*oembeddings.OEmbeddings, error) {
	return oembeddings.FromAttributes(r.Attributes)
}

// OEmbeddingsOrNil derives an [oembeddings.OEmbeddings] instance from the attributes in 'r'. It returns nil if this is not possible.
func (r *Record) OEmbeddingsOrNil() *oembeddings.OEmbeddings {
	oe, _ := oembeddings.FromAttributes(r.Attributes)
	return oe
}
