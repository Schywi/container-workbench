package internals

import (
	"bytes"
	"fmt"
	"net/http"
)

var xataAPIKey = GetEnvVariable("XATA_API_KEY")
var baseURL = GetEnvVariable("XATA_DATABASE_URL")

func createRequest(method, url string, bodyData *bytes.Buffer) (*http.Request, error) {
	var req *http.Request
	var err error

	if method == "GET" || method == "DELETE" || bodyData == nil {
		req, err = http.NewRequest(method, url, nil)
	} else {
		req, err = http.NewRequest(method, url, bodyData)
	}

	if err != nil {
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", xataAPIKey))

	return req, nil
}

func (app *Config) createTodoService(newTodo *TodoRequest) (*TodoResponse, error) {
	fmt.Println("createTodoService:", newTodo)
    insertedTodo, err := InsertTodo(newTodo.Description)
    if err != nil {
        return nil, err
    }

    // Create the response
    createTodo := TodoResponse{
        ID: insertedTodo.Id,
    }
	fmt.Println("createTodoService:", createTodo)
    return &createTodo, nil
}

func (app *Config) deleteTodoService(id string) (string, error) {
	fullURL := fmt.Sprintf("%s:main/tables/Todo/data/%s", baseURL, id)

	client := &http.Client{}
	req, err := createRequest("DELETE", fullURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	return id, nil
}

func (app *Config) getAllTodosService() ([]Todo, error) {
	getTodo, err := GetTodo()
    if err != nil {
        return nil, err
    }
    return getTodo, nil
}
