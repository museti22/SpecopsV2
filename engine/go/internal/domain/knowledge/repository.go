package knowledge

import "errors"

var (
	// ErrKnowledgeNotFound is returned when knowledge base entry is not found
	ErrKnowledgeNotFound = errors.New("knowledge base entry not found")

	// ErrInvalidKnowledge is returned when knowledge base entry is invalid
	ErrInvalidKnowledge = errors.New("invalid knowledge base entry")
)

// Repository defines the interface for knowledge base operations
type Repository interface {
	// Search searches the knowledge base for a keyword
	Search(keyword string, limit int) ([]SearchResult, error)

	// List lists all available topics
	List() ([]string, error)

	// Get retrieves a specific knowledge base entry
	Get(topic string) (*KnowledgeBase, error)

	// Validate validates the knowledge base (wrapper for validate_kb.sh)
	Validate() error
}
