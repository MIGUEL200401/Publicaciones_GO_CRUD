package config

import (
	"database/sql" // para conecciones con sql
	"fmt"
	"log" // imprimir y manejar logs
	"os"

	_ "github.com/lib/pq" //driver postgresSQL
)

var DB *sql.DB //instancia global de la base de datos

//ConnectDB establece conexion con postgreSQL
func ConnectDB() {
	//variables para la conexion
	host     := getEnv("INSCRIPCION_CRUD_PGHOST", "localhost")
	port     := getEnv("INSCRIPCION_CRUD_PGPORT", "5432")
	user     := getEnv("INSCRIPCION_CRUD_PGUSER", "postgres")
	password := getEnv("INSCRIPCION_CRUD_PGPASS", "postgres")
	dbname   := getEnv("INSCRIPCION_CRUD_PGDB", "xchango_db")
	schema   := getEnv("INSCRIPCION_CRUD_PGSCHEMA", "Publicaciones")

	// CADENA DE CONEXION
	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s search_path=%s sslmode=disable",
		host, port, user, password, dbname, schema,
	)

	// abrir conexion db
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("error al conectar:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("no se puede conectar:", err)
	}

	fmt.Println("conexion a base de datos exitosa")
	fmt.Println("Conectado a la db:", dbname, "y esquema:", schema)
	DB = db // ASIGNAR A CONEXION GLOBAL
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}
