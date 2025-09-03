package service

import (
	"errors"
	"go-personal-blog/dao"
	"go-personal-blog/models"
	"go-personal-blog/utils"
)

func Login(userName, password string) (*models.LoginRes, error) {
	// 密碼為admin
	password = utils.Md5Crypt(password, "mszlu")

	user := dao.GetUser(userName, password)
	if user == nil {
		return nil, errors.New("帳號或密碼錯誤")
	}
	uid := user.Uid
	//生成token  jwt技术进行生成 令牌  A.B.C
	token, err := utils.Award(&uid)
	if err != nil {
		return nil, errors.New("token未能生成")
	}
	var userInfo models.UserInfo
	userInfo.Uid = user.Uid
	userInfo.UserName = user.UserName
	userInfo.Avatar = user.Avatar
	var lr = &models.LoginRes{
		Token:    token,
		UserInfo: userInfo,
	}
	return lr, nil
}
