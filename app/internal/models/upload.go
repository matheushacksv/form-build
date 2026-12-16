package models

import "time"

type Upload struct {
	ID          string    `json:"id"`
	OwnerID     string    `json:"-"`
	ObjectKey   string    `json:"-"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	CreatedAt   time.Time `json:"created_at"`
	// URL is the API path that serves the file, e.g. "/files/<id>".
	URL string `json:"url"`
}
