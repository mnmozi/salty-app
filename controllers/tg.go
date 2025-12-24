package controllers

import (
	"fmt"
	"net/http"

	"github.com/mnmozi/salty-app/models"
)

type Tg struct {
	Templates struct {
		New Template
	}
	TgService *models.TgService
}

func (tg Tg) New(w http.ResponseWriter, r *http.Request) {
	var data struct {
		Input  string
		Result string
	}
	data.Input = r.FormValue("Input")
	data.Result = ""
	tg.Templates.New.Execute(w, r, data)
}
func (tg Tg) Suggest(w http.ResponseWriter, r *http.Request) {
	user_prompt := r.FormValue("user_prompt")
	// template := r.FormValue("template")
	template := "ec2-schema.json"

	result, err := tg.TgService.Suggest(&user_prompt, &template)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Something went wrong.", http.StatusInternalServerError)
		return
	}
	var data struct {
		Input  string
		Result string
	}
	data.Input = *result
	data.Result = *result
	tg.Templates.New.Execute(w, r, data)
}
