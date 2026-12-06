package users

import (
	"context"
	"log"

	"github.com/AntonRadchenko/WebPet1/internal/task"
	"github.com/AntonRadchenko/WebPet1/internal/user"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type UserHandler struct {
	service *user.Service
	tasks   *task.Service
}

func NewUserHandler(s *user.Service, t *task.Service) *UserHandler {
	return &UserHandler{service: s, tasks: t}
}

func (h *UserHandler) PostUsers(ctx context.Context, request PostUsersRequestObject) (PostUsersResponseObject, error) {
	params := user.CreateParams{
		Email:    string(request.Body.Email),
		Password: request.Body.Password,
	}

	newUser, err := h.service.CreateUser(ctx, params)
	if err != nil {
		return nil, err
	}

	log.Printf("[POST] User %d created successfully", newUser.ID)

	// Конвертируем string в openapi_types.Email для API ответа
	email := openapi_types.Email(newUser.Email)

	// маппим бизнес-модель в апи-модель
	response := PostUsers201JSONResponse{
		Id:    &newUser.ID,
		Email: &email,
	}
	return response, nil
}

func (h *UserHandler) GetUsers(ctx context.Context, _ GetUsersRequestObject) (GetUsersResponseObject, error) {
	response := make(GetUsers200JSONResponse, 0)

	users, err := h.service.GetUsers(ctx)
	if err != nil {
		return nil, err
	}

	for _, u := range users {
		email := openapi_types.Email(u.Email)

		// маппим бизнес-модель в апи-модель
		response = append(response, User{
			Id:    &u.ID,
			Email: &email,
		})
	}
	log.Printf("[GET] Returned %d users", len(users))
	return response, nil
}

func (h *UserHandler) GetUsersIdTasks(ctx context.Context, request GetUsersIdTasksRequestObject) (GetUsersIdTasksResponseObject, error) {
	tasks, err := h.tasks.GetTasksForUser(ctx, request.Id)
	if err != nil {
		return nil, err
	}

	// маппим бизнес-модель в апи-модель
	response := make(GetUsersIdTasks200JSONResponse, 0, len(tasks))

	for _, t := range tasks {
		response = append(response, Task{
			Id:     &t.ID,
			Task:   &t.Task,
			IsDone: t.IsDone,
			UserId: &t.UserID,
		})
	}

	log.Printf("[GET] Returned %d tasks for user ID %d", len(tasks), request.Id)
	return response, nil
}

func (h *UserHandler) PatchUsersId(ctx context.Context, request PatchUsersIdRequestObject) (PatchUsersIdResponseObject, error) {
	params := user.UpdateParams{}

	// Если поля бади не пустые, то кладем эти поля кладем в структурку
	if request.Body.Email != nil {
		email := string(*request.Body.Email)
		params.Email = &email
	}

	if request.Body.Password != nil {
		params.Password = request.Body.Password
	}

	updatedUser, err := h.service.UpdateUser(ctx, request.Id, params)
	if err != nil {
		return nil, err
	}

	log.Printf("[PATCH] User %d updated successfully", request.Id)

	email := openapi_types.Email(updatedUser.Email)

	// маппим бизнес-модель в апи-модель
	response := PatchUsersId200JSONResponse{
		Id:    &updatedUser.ID,
		Email: &email,
	}
	return response, nil
}

func (h *UserHandler) DeleteUsersId(ctx context.Context, request DeleteUsersIdRequestObject) (DeleteUsersIdResponseObject, error) {
	urlID := request.Id

	if err := h.service.DeleteUser(ctx, urlID); err != nil {
		return nil, err
	}

	log.Printf("[DELETE] User %d deleted successfully", urlID)
	return DeleteUsersId204Response{}, nil
}
