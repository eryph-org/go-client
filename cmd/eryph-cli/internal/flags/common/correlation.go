package common

import (
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// GenerateCorrelationID generates a new UUID for correlation tracking
func GenerateCorrelationID() *openapi_types.UUID {
	correlationID := openapi_types.UUID(uuid.New())
	return &correlationID
}