package service

import (
	"go-personal-blog/config"
	"go-personal-blog/dao"
	"go-personal-blog/models"
	"log"
)

func Writing() (wr models.WritingRes) {
	wr.Title = config.Cfg.Viewer.Title
	wr.CdnURL = config.Cfg.System.CdnURL
	category, err := dao.GetAllCategory()
	if err != nil {
		log.Println(err)
		return
	}
	wr.Categories = category
	return
}
