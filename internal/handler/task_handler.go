package handler

import (
	"TodoAPI/internal/apperror"
	"TodoAPI/internal/dto"
	"TodoAPI/internal/model"
	"TodoAPI/internal/response"
	"TodoAPI/internal/service"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type TaskHandler struct {
    service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
    return &TaskHandler{service}
}

type TasksResponse struct{
	Results int `json:"results"`
	Data []model.Task `json:"data"`
}

func ValidateCreateTask(title string) error{
	length := utf8.RuneCountInString(title)

	if length == 0 || length > 255{
		return errors.New("title must be between 1 and 255 characters");
	}

	return nil
}

func ValidateUpdateTaskData(title *string, completed *bool) error {
    if title == nil && completed == nil {
        return errors.New("at least one field must be provided")
    }

    if title != nil {
        if *title == "" || utf8.RuneCountInString(*title) > 255 {
            return errors.New("title must be between 1 and 255 characters")
        }
    }

    return nil
}

func (h* TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()

	tasks,err := h.service.GetTasks(ctx);

	if err != nil{
		log.Printf("GetTasks failed: %v", err)
		response.JSON(w,http.StatusInternalServerError,dto.APIResponse{
			Status: "fail",
			Message: "Something went very wrong!",
			Data: nil,
		})		
		return
	}

	response.JSON(w,http.StatusOK,dto.APIResponse{
		Status: "success",
		Data: tasks,
	})
}

func (h* TaskHandler) GetTaskById(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id,err :=  strconv.ParseInt(r.PathValue("id"),10,64) 

	if err != nil || id <= 0{
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid ID!",
			Data: nil,
		})	
		return
	}

	task,err := h.service.GetTaskById(ctx,id)

	if err != nil{
		switch{
			case errors.Is(err,apperror.ErrTaskNotFound):
				response.JSON(w,http.StatusNotFound,dto.APIResponse{
					Status: "fail",
					Message: "Task not found!",
					Data: nil,
				})	
			default:
				log.Printf("GetTaskById failed: %v", err)
				response.JSON(w,http.StatusInternalServerError,dto.APIResponse{
					Status: "fail",
					Message: "Something went very wrong!",
					Data: nil,
				})		
		}
		return
	}

	response.JSON(w,http.StatusOK,dto.APIResponse{
		Status: "success",
		Data: task,
	})
}

func (h* TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	var data dto.CreateTaskRequest;

	decoder :=  json.NewDecoder(r.Body); 
	decoder.DisallowUnknownFields()

	// Converting r.Body from Bytes to Struct
	err := decoder.Decode(&data)
	if err != nil{
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid task data!",
			Data: nil,
		})	
		return
	}

	if err = decoder.Decode(&struct{}{}); err != io.EOF {
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid task data!",
			Data: nil,
		})	
		return
	}
	
	// DTO Validation 
	title := strings.TrimSpace(data.Title)

	err = ValidateCreateTask(title)
	if err != nil{
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid task data!",
			Data: nil,
		})
		return
	}

	task,err := h.service.CreateTask(ctx,title);

	if err != nil{
		log.Printf("CreateTaskById failed: %v", err)
		response.JSON(w,http.StatusInternalServerError,dto.APIResponse{
			Status: "error",
			Message: "Something went very wrong!",
			Data: nil,
		})
		return
	}

	response.JSON(w,http.StatusCreated,dto.APIResponse{
		Status: "success",
		Message: "Task created successfully!",
		Data: task,
	})
}

func (h* TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request){
	// Parse ID
	id,err :=  strconv.ParseInt(r.PathValue("id"),10,64) 
	
	if err != nil || id <= 0{
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid ID!",
			Data: nil,
		})	
		return
	}

	var data dto.UpdateTaskRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&data); err != nil {
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid task data!",
			Data: nil,
		})	
		return
	}

	if err = decoder.Decode(&struct{}{}); err != io.EOF {
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid task data!",
			Data: nil,
		})	
		return
	}

	
	if data.Title != nil {
		*data.Title = strings.TrimSpace(*data.Title)
	}

	if err := ValidateUpdateTaskData(data.Title, data.Completed); err != nil {
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid task data!",
			Data: nil,
		})
		return
	}

	ctx := r.Context()

	err = h.service.UpdateTask(ctx,id,data.Title,data.Completed)

	if err != nil{
		switch{
			case errors.Is(err,apperror.ErrTaskNotFound):
				response.JSON(w,http.StatusNotFound,dto.APIResponse{
					Status: "fail",
					Message: "Task not found!",
					Data: nil,
				})	
			default:
				log.Printf("UpdateTask failed: %v", err)
				response.JSON(w,http.StatusInternalServerError,dto.APIResponse{
					Status: "fail",
					Message: "Something went very wrong!",
					Data: nil,
				})		
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h* TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request){
	id,err :=  strconv.ParseInt(r.PathValue("id"),10,64) 

	if err != nil || id <= 0{
		response.JSON(w,http.StatusBadRequest,dto.APIResponse{
			Status: "fail",
			Message: "Invalid ID!",
			Data: nil,
		})	
		return
	}

	ctx := r.Context()

	err = h.service.DeleteTask(ctx,id)

	if err != nil{
		switch{
			case errors.Is(err,apperror.ErrTaskNotFound):
				response.JSON(w,http.StatusNotFound,dto.APIResponse{
					Status: "fail",
					Message: "Task not found!",
					Data: nil,
				})	
			default:
				log.Printf("DeleteTask failed: %v", err)
				response.JSON(w,http.StatusInternalServerError,dto.APIResponse{
					Status: "fail",
					Message: "Something went very wrong!",
					Data: nil,
				})		
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

