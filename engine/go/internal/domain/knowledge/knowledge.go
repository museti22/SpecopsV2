package knowledge

// KnowledgeBase represents knowledge base content
type KnowledgeBase struct {
	Topic    string   // e.g., "go/fiber", "svelte/basics"
	FilePath string   // Path to the markdown file
	Content  string   // Full content
	Tags     []string // Tags for categorization
}

// SearchResult represents a search result from knowledge base
type SearchResult struct {
	Topic       string
	FilePath    string
	Matches     int    // Number of keyword matches
	Preview     string // Preview of matched content
	Relevance   float64
}

// ByRelevance implements sort.Interface for []SearchResult
type ByRelevance []SearchResult

func (a ByRelevance) Len() int           { return len(a) }
func (a ByRelevance) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByRelevance) Less(i, j int) bool { return a[i].Relevance > a[j].Relevance }
