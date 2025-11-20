package services

import (
	"github.com/eonexus/specops-v2/engine/go/internal/domain/knowledge"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/script"
)

// KnowledgeService handles knowledge base operations
type KnowledgeService struct {
	knowledgeRepo knowledge.Repository
	scriptRunner  *script.Runner
}

// NewKnowledgeService creates a new knowledge service
func NewKnowledgeService(
	knowledgeRepo knowledge.Repository,
	scriptRunner *script.Runner,
) *KnowledgeService {
	return &KnowledgeService{
		knowledgeRepo: knowledgeRepo,
		scriptRunner:  scriptRunner,
	}
}

// Search searches the knowledge base
func (s *KnowledgeService) Search(keyword string, limit int) ([]knowledge.SearchResult, error) {
	if limit == 0 {
		limit = 10 // Default limit
	}
	return s.knowledgeRepo.Search(keyword, limit)
}

// List lists all knowledge base topics
func (s *KnowledgeService) List() ([]string, error) {
	return s.knowledgeRepo.List()
}

// Get retrieves a specific knowledge base entry
func (s *KnowledgeService) Get(topic string) (*knowledge.KnowledgeBase, error) {
	return s.knowledgeRepo.Get(topic)
}

// Validate validates the knowledge base
func (s *KnowledgeService) Validate() error {
	result, err := s.scriptRunner.RunValidateKB()
	if err != nil {
		return err
	}
	if !result.Success {
		return knowledge.ErrInvalidKnowledge
	}
	return nil
}
