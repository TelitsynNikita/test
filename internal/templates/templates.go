package templates

import (
	"embed"
	"fmt"
	"io/fs"
)

var (
	//go:embed files/*.sh
	templateFS embed.FS
)

type Repository struct {
	fs fs.FS
}

func New() *Repository {
	return &Repository{fs: templateFS}
}

func (r *Repository) Get(name string) ([]byte, error) {
	if name != "template1" && name != "template2" {
		return nil, fmt.Errorf("unsupported template %q", name)
	}
	return fs.ReadFile(r.fs, "files/"+name+".sh")
}
