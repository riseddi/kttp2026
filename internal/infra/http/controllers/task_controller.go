package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
	"github.com/go-chi/chi/v5"
)

type TaskController struct {
	taskService app.TaskService
}

func NewTaskController(ts app.TaskService) TaskController {
	return TaskController{
		taskService: ts,
	}
}

func (c TaskController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		task, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			log.Printf("TaskController.Save(requests.Bind): %s", err)
			BadRequest(w, errors.New("invalid request body"))
			return
		}

		task.UserId = user.Id
		task.Status = domain.TaskStatus("NEW")

		task, err = c.taskService.Save(task)
		if err != nil {
			log.Printf("TaskController.Save(c.taskService.Save): %s", err)
			InternalServerError(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)

		Success(w, taskDto)
	}
}

func (c TaskController) FindList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		tasks, err := c.taskService.FindList(user.Id)
		if err != nil {
			log.Printf("TaskController.FindList(c.taskService.FindList): %s", err)
			InternalServerError(w, err)
			return
		}

		var tasksDto []resources.TaskDto
		for _, t := range tasks {
			tasksDto = append(tasksDto, resources.TaskDto{}.DomainToDto(t))
		}

		Success(w, tasksDto)
	}
}

func (c TaskController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		idStr := chi.URLParam(r, "id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			BadRequest(w, errors.New("invalid task id"))
			return
		}

		res, err := c.taskService.Find(id)
		if err != nil {
			NotFound(w, errors.New("task not found"))
			return
		}

		task, ok := res.(domain.Task)
		if !ok {
			InternalServerError(w, errors.New("failed to cast task interface"))
			return
		}

		if task.UserId != user.Id {
			Forbidden(w, errors.New("access denied"))
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)

		Success(w, taskDto)
	}
}

func (c TaskController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		idStr := chi.URLParam(r, "id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			BadRequest(w, errors.New("invalid task id"))
			return
		}

		res, err := c.taskService.Find(id)
		if err != nil {
			NotFound(w, errors.New("task not found"))
			return
		}

		task, ok := res.(domain.Task)
		if !ok {
			InternalServerError(w, errors.New("failed to cast task interface"))
			return
		}

		if task.UserId != user.Id {
			Forbidden(w, errors.New("access denied"))
			return
		}

		updTask, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			log.Printf("TaskController.Update(requests.Bind): %s", err)
			BadRequest(w, errors.New("invalid request body"))
			return
		}

		task.Title = updTask.Title
		task.Description = updTask.Description
		task.Deadline = updTask.Deadline

		task, err = c.taskService.Update(task)
		if err != nil {
			log.Printf("TaskController.Update(c.taskService.Update): %s", err)
			InternalServerError(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)

		Success(w, taskDto)
	}
}

func (c TaskController) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		idStr := chi.URLParam(r, "id")
		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			BadRequest(w, errors.New("invalid task id"))
			return
		}

		res, err := c.taskService.Find(id)
		if err != nil {
			NotFound(w, errors.New("task not found"))
			return
		}

		task, ok := res.(domain.Task)
		if !ok {
			InternalServerError(w, errors.New("failed to cast task interface"))
			return
		}

		if task.UserId != user.Id {
			Forbidden(w, errors.New("access denied"))
			return
		}

		err = c.taskService.Delete(task.Id)
		if err != nil {
			log.Printf("TaskController.Delete(c.taskService.Delete): %s", err)
			InternalServerError(w, err)
			return
		}

		noContent(w)
	}
}