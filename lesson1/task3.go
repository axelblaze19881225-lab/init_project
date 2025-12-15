package lesson1

import (
	"fmt"

	"gorm.io/gorm"
)

// 用户
type User struct {
	gorm.Model // Standard field for the primary key
	Name       string
	Posts      []Post
	PostCount  int64
}

// 博客文章
type Post struct {
	gorm.Model
	Name          string
	UserId        uint
	User          User
	Comments      []Comment
	CommentStatus string
}

// 博客文章的钩子函数 在文章创建时自动更新用户的文章数量统计字段
func (p *Post) AfterCreate(tx *gorm.DB) (err error) {
	var count int64
	tx.Model(&Post{}).Where("user_id = ?", p.UserId).Count(&count)
	tx.Model(&User{}).Where("id = ?", p.UserId).Update("post_count", count)
	return
}

// 评论
type Comment struct {
	gorm.Model
	Content string
	PostId  uint
}

//在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"

func (c *Comment) AfterDelete(tx *gorm.DB) (err error) {
	var count int64
	tx.Model(&Comment{}).Where("post_id = ?", c.PostId).Count(&count)
	if count == 0 {
		// 假设文章有一个评论状态字段 comment_status
		tx.Model(&Post{}).Where("id = ?", c.PostId).Update("comment_status", "无评论")
	}
	return
}

// 执行
func Run(db *gorm.DB) {

	fmt.Println("------task 3 begin------ ")
	//创建这些模型对应的数据库表
	// db.AutoMigrate(&User{})
	// db.AutoMigrate(&Post{})
	// db.AutoMigrate(&Comment{})

	//新增用户
	// user := User{Name: "Anyafei"}
	// db.Create(&user)

	//查询用户
	// var user User
	// db.Debug().First(&user)
	// fmt.Println("User:", user)

	//新增文章
	// post := Post{Name: "First Post", UserId: 1}
	// db.Debug().Create(&post)
	// post1 := Post{Name: "Second Post", UserId: 1}
	// db.Debug().Create(&post1)

	//查询文章及其对应的用户信息
	// post := Post{}
	// db.Debug().Preload("User").First(&post)
	// fmt.Println("Post:", post)
	// fmt.Println("Post's User:", post.User)

	//新增评论
	// comment := Comment{Content: "Great post!", PostId: 1}
	// db.Debug().Create(&comment)
	// comment1 := Comment{Content: "Good post!", PostId: 1}
	// db.Debug().Create(&comment1)
	// comment2 := Comment{Content: "Interesting post!", PostId: 2}
	// db.Debug().Create(&comment2)

	//批量新增评论
	// coments := []Comment{
	// 	{Content: "Interesting post!", PostId: 2},
	// 	{Content: "Nice post!", PostId: 2},
	// }
	// db.Debug().Create(&coments)

	//查询某个用户发布的所有文章及其对应的评论信息
	// user := User{}
	// db.Debug().Preload("Posts").Preload("Posts.Comments").First(&user, 1)
	// fmt.Println("User:", user)

	//查询评论数量最多的文章信息
	// comment := Comment{}
	// db.Debug().Model(&Comment{}).Select("post_id, count(*) as comment_count").Group("post_id").Order("comment_count desc").Limit(1).Scan(&comment)
	// post := Post{}
	// db.Debug().First(&post, comment.PostId)
	// fmt.Println("Post with most comments:", post)

	//测试文章创建后用户文章数量的更新
	// user := User{}
	// db.Debug().First(&user, 1)
	// fmt.Println("User before creating post:", user)
	// post := Post{Name: "Third Post", UserId: 1}
	// db.Debug().Create(&post)
	// db.Debug().First(&user, 1)
	// fmt.Println("User after creating post:", user)

	//测试删除评论后文章评论状态的更新
	// comment := Comment{}
	// db.Debug().First(&comment, 3)
	// fmt.Println("Comment to be deleted:", comment)
	// db.Debug().Delete(&comment)

	// post := Post{}
	// db.Debug().First(&post, comment.PostId)
	// fmt.Println("Post after deleting comment:", post)

	fmt.Println("------task 3 end------ ")
}
