package views

import (
	"errors"
	"fmt"
	"go-personal-blog/common"
	"go-personal-blog/service"
	"log"
	"net/http"
	"strconv"
)

func (*HTMLApi) Index(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Index handler called")

	index := common.Template.Index
	if err := r.ParseForm(); err != nil {
		log.Println("表單獲取失敗", err)
		index.WriteError(w, errors.New("系統錯誤，請聯繫管理員！"))
	}
	pageStr := r.Form.Get("page")
	page := 1
	if pageStr != "" {
		page, _ = strconv.Atoi(pageStr)
	}
	pageSize := 10
	hr, err := service.GetAllIndexInfo(page, pageSize)

	if err != nil {
		log.Println("Index獲取數據錯誤", err)
		index.WriteError(w, errors.New("系統錯誤，請聯繫管理員！"))
	}
	// fmt.Printf("Posts count: %d\n", len(hr.Posts))
	// fmt.Printf("Posts data: %+v\n", hr.Posts)
	// fmt.Printf("Template: %+v\n", index.Template != nil)

	index.WriteData(w, hr)
}
