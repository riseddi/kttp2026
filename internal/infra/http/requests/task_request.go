package requests // Виправлено: request -> requests

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
)

type TaskRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	Deadline    *int64 `json:"deadline"` // Виправлено пробіл після двокрапки
}

func (r TaskRequest) ToDomainModel() (interface{}, error) { // Виправлено: ToDamainModel -> ToDomainModel
	var timeUnix int64
	if r.Deadline != nil { // Виправлено пробіл: ! = -> !=
		timeUnix = *r.Deadline
	}
	var deadline *time.Time
	if timeUnix != 0 {
		dl := time.Unix(timeUnix, 0)
		deadline = &dl
	}
	return domain.Task{
		Title:       r.Title,
		Description: r.Description,
		Deadline:    deadline, // Виправлено: додано передачу дедлайну
	}, nil
}
