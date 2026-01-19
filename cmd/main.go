package main

import (
	"Lab1/internal/api"
	"log"

	_ "Wi-Fi-router-bandwidth-backend/docs"
)

func main(){
	log.Println("Application start!")
	api.StartServer()
	
	log.Println("Application terminated!")
}