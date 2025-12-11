package main

import "github.com/zdWang04/go-web-learn/internal/models"

type templaterData struct {
	// templaterData 持有向html动态传入的数据
	Snippet  *models.Snippet
	Snippets []*models.Snippet
}
