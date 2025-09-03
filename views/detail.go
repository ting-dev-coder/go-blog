package views

import (
	"errors"
	"go-personal-blog/common"
	"go-personal-blog/service"
	"net/http"
	"strconv"
	"strings"
)

func (*HTMLApi) Detail(w http.ResponseWriter, r *http.Request) {
	detailTemplate := common.Template.Detail

	path := r.URL.Path
	pIdStr := strings.TrimPrefix(path, "/p/")
	// 7.html
	pIdStr = strings.TrimSuffix(pIdStr, ".html")

	pId, err := strconv.Atoi(pIdStr)
	if err != nil {
		detailTemplate.WriteError(w, errors.New("不識別路徑請求"))
		return
	}
	postRes, err := service.GetPostDetail(pId)
	if err != nil {
		detailTemplate.WriteError(w, errors.New("查詢出錯"))
	}
	detailTemplate.WriteData(w, postRes)
}
