// Package embeddingsdb defines the core types (records, signatures, requests and responses)
// used to store and query embeddings in an embeddings database, along with functions for
// converting them to and from their gRPC equivalents.
package embeddingsdb

import (
	"fmt"

	"github.com/sfomuseum/go-embeddingsdb/oembeddings"
)

// GetRecordRequest is a struct containing properties for retrieving a single record from an embeddings database.
type GetRecordRequest struct {
	// Provider is the name (or context) of the provider responsible for DepictionId.
	Provider string `json:"provider"`
	// Model is the name of the model to specify when querying for similar embeddings.
	Model string `json:"model"`
	// DepictionId is the unique identifier for the depiction for which embeddings have been generated.
	DepictionId string `json:"depiction_id"`
}

// Key returns the string "{PROVIDER}-{DEPICTION_ID}-{MODEL}" identifying the requested record.
func (r *GetRecordRequest) Key() string {
	return fmt.Sprintf("%s-%s-%s", r.Provider, r.DepictionId, r.Model)
}

// GetRecordResponse is a struct containing the record returned for a [GetRecordRequest].
type GetRecordResponse struct {
	// Record is the record matching the request.
	Record *Record `json:"record"`
}

// RemoveRecordRequest is a struct containing properties for removing a single record from an embeddings database.
type RemoveRecordRequest struct {
	// Provider is the name (or context) of the provider responsible for DepictionId.
	Provider string `json:"provider"`
	// Model is the name of the model to specify when querying for similar embeddings.
	Model string `json:"model"`
	// DepictionId is the unique identifier for the depiction for which embeddings have been generated.
	DepictionId string `json:"depiction_id"`
}

// Key returns the string "{PROVIDER}-{DEPICTION_ID}-{MODEL}" identifying the record to remove.
func (r *RemoveRecordRequest) Key() string {
	return fmt.Sprintf("%s-%s-%s", r.Provider, r.DepictionId, r.Model)
}

// SimilarRecordsByIdRequest is a struct containing properties for querying records similar to an existing record
// identified by provider, model and depiction ID.
type SimilarRecordsByIdRequest struct {
	// Provider is the name (or context) of the provider responsible for DepictionId.
	Provider string `json:"provider"`
	// Model is the name of the model to specify when querying for similar embeddings.
	Model string `json:"model"`
	// DepictionId is the unique identifier for the depiction for which embeddings have been generated.
	DepictionId string `json:"depiction_id"`
}

// SimilarRecordsRequest is a struct containing properties for retrieving records from an embeddings database.
type SimilarRecordsRequest struct {
	// Model is the name of the model to specify when querying for similar embeddings.
	Model string `json:"model"`
	// Embeddings are the embeddings to use for querying similar records.
	Embeddings []float32 `json:"embeddings"`
	// Exclude is zero or more depiction IDs to explicitly exclude from results.
	Exclude []string `json:"exclude,omitempty"`
}

// SimilarRecordResponse is a struct containing the records returned for a similarity query.
type SimilarRecordResponse struct {
	// Records are the records similar to the query, each with its distance from the query embeddings.
	Records []*SimilarRecord `json:"records"`
}

// SimilarRecord is a struct containing properties for similar records returned from an embeddings database.
type SimilarRecord struct {
	// Provider is the name (or context) of the provider responsible for DepictionId.
	Provider string `json:"provider"`
	// DepictionId is the unique identifier for the depiction associated with the result.
	DepictionId string `json:"depiction_id"`
	// SubjectId is the unique identifier for the subject associated with the result depiction.
	SubjectId string `json:"subject_id"`
	// Distance is the distance between the input embeddings and the result embeddings.
	// Note that it is encoded in JSON using the key "similarity".
	Distance float32 `json:"similarity"`
	// Attributes is an arbitrary map of key-value properties associated with the embeddings.
	Attributes map[string]string `json:"attributes"`
}

// OEmbeddings derives an [oembeddings.OEmbeddings] instance from the attributes in 'r'.
func (r *SimilarRecord) OEmbeddings() (*oembeddings.OEmbeddings, error) {
	return oembeddings.FromAttributes(r.Attributes)
}

// OEmbeddingsOrNil derives an [oembeddings.OEmbeddings] instance from the attributes in 'r'. It returns nil if this is not possible.
func (r *SimilarRecord) OEmbeddingsOrNil() *oembeddings.OEmbeddings {
	oe, _ := oembeddings.FromAttributes(r.Attributes)
	return oe
}
