package models

import (
	"database/sql"
	"errors"
	"time"
)

// 单个snippet
type Snippet struct {
	ID      int
	Title   string
	Content string
	Created time.Time
	Expires time.Time
}

// 包装数据库连接池
type SnippetModel struct {
	DB *sql.DB
}

// 插入新的 snippet
func (m *SnippetModel) Insert(title, content string, expires int) (int, error) {
	stmt := `INSERT INTO snippets (title, content, created, expires)
	VALUES(?, ?, UTC_TIMESTAMP(), DATE_ADD(UTC_TIMESTAMP(), INTERVAL ? DAY))`

	result, err := m.DB.Exec(stmt, title, content, expires)

	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId() // 返回新插入数据的id
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// ID 查询 snippet
func (m *SnippetModel) Get(id int) (*Snippet, error) {

	// 初始化一个 snippet 储存结果
	s := &Snippet{}

	// 向数据库请求得到值
	stmt := `SELECT id, title, content, created, expires
	FROM snippets WHERE id=?`
	err := m.DB.QueryRow(stmt, id).Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoRecord
		} else {
			return nil, err
		}
	}
	return s, nil
}

// 返回 10 个最新被创建的 snippet
func (m *SnippetModel) Latest() ([]*Snippet, error) {
	// 返回没有过期的最新创建的10条 snippets
	stmt := `SELECT id, title, content, created, expires FROM snippets 
	WHERE expires > UTC_TIMESTAMP() ORDER BY id DESC LIMIT 10`

	// rows 包含查询结果
	rows, err := m.DB.Query(stmt)

	// 查询失败处理
	if err != nil {
		return nil, err
	}

	// 确保 Latest 执行完后再关闭连接，一定要在查询后关闭，如果Query返回错误，
	// rows 实际上是空指针，会导致尝试在空指针上调用方法会触发 panic
	defer rows.Close()

	// 初始化 Snippet{} 切片，存储查询结果
	snippets := []*Snippet{}

	for rows.Next() {
		s := &Snippet{}

		err = rows.Scan(&s.ID, &s.Title, &s.Content, &s.Created, &s.Expires)
		if err != nil {
			return nil, err
		}

		snippets = append(snippets, s)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return snippets, nil
}
