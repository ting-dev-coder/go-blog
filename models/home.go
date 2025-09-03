package models

import (
	"go-personal-blog/config"
)

type HomeResponse struct {
	config.Viewer
	Category []Category
	Posts    []PostMore
	Total    int
	Page     int
	Pages    []int
	PageEnd  bool
}
