package dao

import (
	"go-personal-blog/models"
	"log"
)

func GetCategoryNameById(cId int) string {
	row := DB.QueryRow("select name from blog_category where cid=?", cId)

	if row.Err() != nil {
		log.Println("GetCategoryNameById", row.Err())
	}
	var categoryName string
	row.Scan(&categoryName)
	return categoryName

}

func GetAllCategory() ([]models.Category, error) {

	rows, err := DB.Query("select * from blog_category")
	if err != nil {
		log.Println("GetAllCategory 查詢分類失敗", err)
		return nil, err
	}

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err = rows.Scan(&category.Cid, &category.Name, &category.CreateAt, &category.UpdateAt)
		if err != nil {
			log.Println("GetAllCategory 取值分類失敗", err)
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}
