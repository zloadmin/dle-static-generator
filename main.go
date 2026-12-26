package main

import (
	"dle-static-generator/config"
	"dle-static-generator/internal/commandExecutor"
	"dle-static-generator/internal/commandGenerator"
	"dle-static-generator/internal/mysql"
	"dle-static-generator/internal/postCounter"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {

	if len(os.Args) < 3 {
		log.Fatal("Usage: app <siteName> <sessionName>")
	}

	siteName := os.Args[1]
	sessionName := os.Args[2]

	log.Println("Site:", siteName)
	log.Println("Session name:", sessionName)

	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using environment variables")
		return
	}

	site, err := config.Load(siteName, sessionName)
	if err != nil {
		log.Fatal(err)
		return
	}

	db, err := mysql.Connect(site)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer db.Close()

	counter, err := postCounter.New(db, site)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Main: %d\n", counter.Main)
	log.Printf("Categories: %+v\n", counter.Categories)

	generator, err := commandGenerator.New(db, site, counter, false)
	if err != nil {
		log.Fatal(err)
	}

	if err := generator.Generate(); err != nil {
		log.Fatal(err)
	}
	//for _, command := range generator.Commands {
	//	log.Printf("Command: %+v\n", command)
	//}
	//////command executer
	//for id, _ := range generator.GetExistsPostFile() {
	//	log.Println(id)
	//}
	//content := []byte(strings.Join(generator.Commands, "\n") + "\n")
	//os.WriteFile(sessionName+".txt", content, 0644)

	//log.Printf("Commands generated : %d\n", len(generator.Commands))
	executor := commandExecutor.New(5)
	if err := executor.Execute(generator.Commands); err != nil {
		log.Println("Command execution error:", err)
	}

}
