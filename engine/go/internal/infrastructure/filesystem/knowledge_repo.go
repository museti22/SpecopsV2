package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/knowledge"
)

// KnowledgeRepository implements knowledge.Repository using the filesystem
type KnowledgeRepository struct {
	specOpsRoot string
}

// NewKnowledgeRepository creates a new filesystem-based knowledge repository
func NewKnowledgeRepository(specOpsRoot string) *KnowledgeRepository {
	return &KnowledgeRepository{
		specOpsRoot: specOpsRoot,
	}
}

// knowledgeBasePath returns the path to knowledge-base directory
func (r *KnowledgeRepository) knowledgeBasePath() string {
	return filepath.Join(r.specOpsRoot, "knowledge-base")
}

// Search searches the knowledge base for a keyword
func (r *KnowledgeRepository) Search(keyword string, limit int) ([]knowledge.SearchResult, error) {
	var results []knowledge.SearchResult

	kbPath := r.knowledgeBasePath()

	err := filepath.Walk(kbPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if !isKnowledgeFile(path) {
			return nil
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		contentStr := string(content)
		lowerContent := strings.ToLower(contentStr)
		lowerKeyword := strings.ToLower(keyword)

		// Count matches
		matches := strings.Count(lowerContent, lowerKeyword)
		if matches == 0 {
			return nil
		}

		// Get relative path
		relPath, _ := filepath.Rel(r.specOpsRoot, path)

		// Extract preview
		preview := r.extractPreview(contentStr, keyword, 200)

		results = append(results, knowledge.SearchResult{
			Topic:     relPath,
			FilePath:  path,
			Matches:   matches,
			Preview:   preview,
			Relevance: float64(matches),
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to search knowledge base: %w", err)
	}

	// Sort by relevance
	sort.Sort(knowledge.ByRelevance(results))

	// Limit results
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

// extractPreview extracts a preview around the keyword
func (r *KnowledgeRepository) extractPreview(content, keyword string, maxLen int) string {
	lowerContent := strings.ToLower(content)
	lowerKeyword := strings.ToLower(keyword)

	idx := strings.Index(lowerContent, lowerKeyword)
	if idx == -1 {
		if len(content) > maxLen {
			return content[:maxLen] + "..."
		}
		return content
	}

	start := idx - 50
	if start < 0 {
		start = 0
	}

	end := idx + len(keyword) + 100
	if end > len(content) {
		end = len(content)
	}

	preview := content[start:end]
	if start > 0 {
		preview = "..." + preview
	}
	if end < len(content) {
		preview = preview + "..."
	}

	return preview
}

// List lists all available topics
func (r *KnowledgeRepository) List() ([]string, error) {
	var topics []string

	kbPath := r.knowledgeBasePath()

	err := filepath.Walk(kbPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if !isKnowledgeFile(path) {
			return nil
		}

		relPath, _ := filepath.Rel(kbPath, path)
		topics = append(topics, relPath)

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list knowledge base: %w", err)
	}

	sort.Strings(topics)
	return topics, nil
}

// Get retrieves a specific knowledge base entry
func (r *KnowledgeRepository) Get(topic string) (*knowledge.KnowledgeBase, error) {
	path := filepath.Join(r.knowledgeBasePath(), topic)

	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, knowledge.ErrKnowledgeNotFound
		}
		return nil, fmt.Errorf("failed to read knowledge file: %w", err)
	}

	return &knowledge.KnowledgeBase{
		Topic:    topic,
		FilePath: path,
		Content:  string(content),
	}, nil
}

// Validate validates the knowledge base (wrapper for validate_kb.sh)
func (r *KnowledgeRepository) Validate() error {
	kbPath := r.knowledgeBasePath()
	info, err := os.Stat(kbPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("knowledge base directory not found at %s", kbPath)
		}
		return fmt.Errorf("failed to stat knowledge base: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("knowledge base path %s is not a directory", kbPath)
	}

	var filesChecked int
	var invalidFiles []string

	err = filepath.Walk(kbPath, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		if !isKnowledgeFile(path) {
			return nil
		}
		filesChecked++
		if info.Size() == 0 {
			invalidFiles = append(invalidFiles, fmt.Sprintf("%s (empty file)", path))
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			invalidFiles = append(invalidFiles, fmt.Sprintf("%s (read error: %v)", path, readErr))
			return nil
		}
		content := strings.TrimSpace(string(data))
		if content == "" {
			invalidFiles = append(invalidFiles, fmt.Sprintf("%s (only whitespace)", path))
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("failed to walk knowledge base: %w", err)
	}

	if filesChecked == 0 {
		return fmt.Errorf("knowledge base is empty (no .md or .toon files found under %s)", kbPath)
	}
	if len(invalidFiles) > 0 {
		return fmt.Errorf("invalid knowledge files: %s", strings.Join(invalidFiles, "; "))
	}
	return nil
}

func isKnowledgeFile(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".toon")
}
