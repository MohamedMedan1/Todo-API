package response

import (
	"TodoAPI/internal/dto"
	"encoding/json"
	"log"
	"net/http"
)

func JSON(w http.ResponseWriter,status int,payload dto.APIResponse){	
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
    }
	res,err := json.Marshal(payload); 

	if err != nil{
		http.Error(w,"Something went very wrong!",http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(status)

	if _,err = w.Write(res); err != nil{
    	log.Printf("failed to write response: %v", err)
	}
}
