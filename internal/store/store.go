package store

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Server struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	Image       string    `json:"image"` // container image
	Tags        []string  `json:"tags"`
	Stars       int       `json:"stars"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func New(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	return s, s.migrate()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS servers (
			name        TEXT PRIMARY KEY,
			description TEXT,
			author      TEXT,
			image       TEXT NOT NULL,
			tags        TEXT,
			stars       INTEGER DEFAULT 0,
			version     TEXT DEFAULT '0.1.0',
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	return err
}

func (s *Store) Search(query string) ([]Server, error) {
	rows, err := s.db.Query(`
		SELECT name, description, author, image, version, stars
		FROM servers
		WHERE name LIKE ? OR description LIKE ? OR tags LIKE ?
		ORDER BY stars DESC LIMIT 20`,
		"%"+query+"%", "%"+query+"%", "%"+query+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []Server
	for rows.Next() {
		var sv Server
		if err := rows.Scan(&sv.Name, &sv.Description, &sv.Author, &sv.Image, &sv.Version, &sv.Stars); err != nil {
			return nil, err
		}
		servers = append(servers, sv)
	}
	return servers, nil
}

func (s *Store) Get(name string) (*Server, error) {
	var sv Server
	err := s.db.QueryRow(`
		SELECT name, description, author, image, version, stars
		FROM servers WHERE name = ?`, name).
		Scan(&sv.Name, &sv.Description, &sv.Author, &sv.Image, &sv.Version, &sv.Stars)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &sv, err
}

func (s *Store) Publish(sv *Server) error {
	_, err := s.db.Exec(`
		INSERT INTO servers (name, description, author, image, tags, version)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			description = excluded.description,
			image       = excluded.image,
			tags        = excluded.tags,
			version     = excluded.version`,
		sv.Name, sv.Description, sv.Author, sv.Image, joinTags(sv.Tags), sv.Version)
	return err
}

func (s *Store) Star(name string) error {
	_, err := s.db.Exec(`UPDATE servers SET stars = stars + 1 WHERE name = ?`, name)
	return err
}

func (s *Store) List() ([]Server, error) {
	rows, err := s.db.Query(`
		SELECT name, description, author, image, version, stars
		FROM servers ORDER BY stars DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []Server
	for rows.Next() {
		var sv Server
		if err := rows.Scan(&sv.Name, &sv.Description, &sv.Author, &sv.Image, &sv.Version, &sv.Stars); err != nil {
			return nil, err
		}
		servers = append(servers, sv)
	}
	return servers, nil
}

func joinTags(tags []string) string {
	result := ""
	for i, t := range tags {
		if i > 0 {
			result += ","
		}
		result += t
	}
	return result
}
