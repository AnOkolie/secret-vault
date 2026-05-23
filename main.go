package secretvault

import (
	"log"

	"github.com/joho/godotenv"
)

func main(){
	err := godotenv.Load()
	if(err != nil){
		log.Fatal("error getting env variables")
	}
}