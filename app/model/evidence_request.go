package model

const (
	EvidenceTypeCertificate = "certificate"
	EvidenceTypeDocument    = "document"
	EvidenceTypePhoto       = "photo"
	EvidenceTypeLink        = "link"
)

var ValidEvidenceTypes = map[string]bool{
	EvidenceTypeCertificate: true,
	EvidenceTypeDocument:    true,
	EvidenceTypePhoto:       true,
	EvidenceTypeLink:        true,
}

type CreateEvidenceRequest struct {
	Title        string  `json:"title"`
	Description  *string `json:"description"`
	FileURL      *string `json:"file_url"`
	EvidenceType *string `json:"evidence_type"`
}

type UpdateEvidenceRequest struct {
	Title        string  `json:"title"`
	Description  *string `json:"description"`
	FileURL      *string `json:"file_url"`
	EvidenceType *string `json:"evidence_type"`
}
