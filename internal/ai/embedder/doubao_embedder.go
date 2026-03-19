package embedder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gogf/gf/v2/frame/g"
)

type DoubaoEmbedderConfig struct {
	APIKey  string
	BaseURL string // e.g., "https://ark.cn-beijing.volces.com/api/v3"
	Model   string // e.g., "doubao-embedding-text-240715"
}

type DoubaoEmbedder struct {
	config *DoubaoEmbedderConfig
}

// Implement embedding.Embedder interface
func (d *DoubaoEmbedder) EmbedStrings(ctx context.Context, texts []string) ([][]float64, error) {
	embeddings := make([][]float64, 0, len(texts))

	for _, text := range texts {
		embedding, err := d.embedSingleText(ctx, text)
		if err != nil {
			return nil, err
		}
		embeddings = append(embeddings, embedding)
	}

	return embeddings, nil
}

func (d *DoubaoEmbedder) embedSingleText(ctx context.Context, text string) ([]float64, error) {
	requestBody := map[string]interface{}{
		"model": d.config.Model,
		"input": map[string]interface{}{
			"texts": []string{text},
		},
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", d.config.BaseURL+"/embeddings", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", d.config.APIKey))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	// Parse ByteDance response format
	if data, ok := result["data"].([]interface{}); ok && len(data) > 0 {
		if firstItem, ok := data[0].(map[string]interface{}); ok {
			if embedding, ok := firstItem["embedding"].([]interface{}); ok {
				floatEmbedding := make([]float64, len(embedding))
				for i, v := range embedding {
					if f, ok := v.(float64); ok {
						floatEmbedding[i] = f
					}
				}
				return floatEmbedding, nil
			}
		}
	}

	return nil, fmt.Errorf("unexpected response format")
}

// NewDoubaoEmbedder creates a new Doubao embedder from config
func NewDoubaoEmbedder(ctx context.Context, config *DoubaoEmbedderConfig) (*DoubaoEmbedder, error) {
	return &DoubaoEmbedder{config: config}, nil
}

// NewDoubaoEmbedderFromCfg loads config from g.Cfg and creates embedder
func NewDoubaoEmbedderFromCfg(ctx context.Context) (*DoubaoEmbedder, error) {
	apiKey, err := g.Cfg().Get(ctx, "doubao_embedding_model.api_key")
	if err != nil {
		return nil, err
	}
	baseURL, err := g.Cfg().Get(ctx, "doubao_embedding_model.base_url")
	if err != nil {
		return nil, err
	}
	model, err := g.Cfg().Get(ctx, "doubao_embedding_model.model")
	if err != nil {
		return nil, err
	}

	config := &DoubaoEmbedderConfig{
		APIKey:  apiKey.String(),
		BaseURL: baseURL.String(),
		Model:   model.String(),
	}

	embedder, err := NewDoubaoEmbedder(ctx, config)
	if err != nil {
		log.Printf("failed to create Doubao embedder: %v\n", err)
		return nil, err
	}

	return embedder, nil
}
