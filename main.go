package main

import (
	"bufio"
	clientesApp "contabilidad/internal/clientes"
	clientesHTTP "contabilidad/internal/clientes/adapters/httpapi"
	clientesMysql "contabilidad/internal/clientes/adapters/mysql"
	cuentasApp "contabilidad/internal/cuentas"
	cuentasHTTP "contabilidad/internal/cuentas/adapters/httpapi"
	cuentasMysql "contabilidad/internal/cuentas/adapters/mysql"
	partidasApp "contabilidad/internal/partidas"
	partidasHTTP "contabilidad/internal/partidas/adapters/httpapi"
	partidasMysql "contabilidad/internal/partidas/adapters/mysql"
	proveedoresApp "contabilidad/internal/proveedores"
	proveedoresHTTP "contabilidad/internal/proveedores/adapters/httpapi"
	proveedoresMysql "contabilidad/internal/proveedores/adapters/mysql"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

var db *sql.DB

func main() {
	// Abrir el archivo de configuración
	file, err := os.Open("config.cfg")
	if err != nil {
		fmt.Println("Error al abrir el archivo de configuración:", err)
		return
	}
	defer file.Close()
	var config DatabaseConfig
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "=")
		if len(parts) != 2 {
			fmt.Println("Formato de línea inválido:", line)
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		//case "DRIVER":
		//	config.Driver = value
		case "HOST":
			config.Host = value
		case "PORT":
			port, err := strconv.Atoi(value)
			if err != nil {
				fmt.Println("Error al convertir el puerto a entero:", err)
				continue
			}
			config.Port = port
		case "USER":
			config.User = value
		case "PASSWORD":
			config.Password = value
		case "DBNAME":
			config.DBName = value
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error al leer el archivo de configuración:", err)
	}
	db, err = sql.Open("mysql", config.User+":"+config.Password+"@tcp("+config.Host+":"+strconv.Itoa(config.Port)+")/"+config.DBName)
	if err != nil {
		fmt.Println("Error al conectar a la base de datos:", err)
		return
	}
	cuentaRepo := cuentasMysql.NewRepository(db)
	cuentaService := cuentasApp.NewService(cuentaRepo)
	cuentaHandler := cuentasHTTP.NewHandler(cuentaService)
	partidaRepo := partidasMysql.NewRepository(db) // <- si no existe aún, créala aquí
	clienteRepo := clientesMysql.NewRepository(db)
	clienteService := clientesApp.NewService(clienteRepo, partidaRepo)
	clienteHandler := clientesHTTP.NewHandler(clienteService)
	proveedorRepo := proveedoresMysql.NewRepository(db)
	proveedorService := proveedoresApp.NewService(proveedorRepo, partidaRepo)
	proveedorHandler := proveedoresHTTP.NewHandler(proveedorService)

	// Reutilizamos cuentaRepo (adapters/mysql de CUENTAS) como el "validador de cuentas".
	// Ya implementa Existe(codigo string) (bool, error), así que cumple la interfaz
	// ports.CuentaValidator de partidas sin escribir código adicional.
	partidaService := partidasApp.NewService(partidaRepo, cuentaRepo)
	partidaHandler := partidasHTTP.NewHandler(partidaService)
	// Verificar la conexión
	/* 	fmt.Println("HOST: ", config.Host)
	   	fmt.Println("PORT: ", config.Port)
	   	fmt.Println("USER: ", config.User)
	   	fmt.Println("PASSWORD: ", config.Password)
	   	fmt.Println("DBNAME: ", config.DBName) */
	/* 	var result int
	   	err = db.QueryRow("SELECT 1").Scan(&result)
	   	if err != nil {
	   		fmt.Println("Error al verificar la conexión:", err)
	   		return
	   	} */
	// Manejador para servir las páginas HTML
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "inicio.html")
	})
	http.HandleFunc("/cuentas", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "cuentas/cuentasmant.html")
	})
	http.HandleFunc("/cuentasIngreso", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "cuentas/cuentasing.html")
	})
	// Manejador para procesar datos enviados desde el formulario
	http.HandleFunc("/procesaingresoCuenta", cuentaHandler.Insertar)

	http.HandleFunc("/cuentasConsulta", cuentaHandler.Consultar)

	http.HandleFunc("/editarCuenta", cuentaHandler.Editar)
	http.HandleFunc("/eliminarCuenta", cuentaHandler.Eliminar)

	http.HandleFunc("/obtenerclientes", func(w http.ResponseWriter, r *http.Request) {
		ObtenerClientes(w, r)
	})

	http.HandleFunc("/clientes", clienteHandler.Listar)
	http.HandleFunc("/clientes/nuevo", clienteHandler.Nuevo)
	http.HandleFunc("/clientes/guardar", clienteHandler.Guardar)
	http.HandleFunc("/clientes/editar", clienteHandler.Editar)
	http.HandleFunc("/clientes/actualizar", clienteHandler.Actualizar)
	http.HandleFunc("/clientes/eliminar", clienteHandler.Eliminar)

	http.HandleFunc("/obtenerproveedores", func(w http.ResponseWriter, r *http.Request) {
		ObtenerProveedores(w, r)
	})

	http.HandleFunc("/proveedores", proveedorHandler.Listar)
	http.HandleFunc("/proveedores/nuevo", proveedorHandler.Nuevo)
	http.HandleFunc("/proveedores/guardar", proveedorHandler.Guardar)
	http.HandleFunc("/proveedores/editar", proveedorHandler.Editar)
	http.HandleFunc("/proveedores/actualizar", proveedorHandler.Actualizar)
	http.HandleFunc("/proveedores/eliminar", proveedorHandler.Eliminar)

	http.HandleFunc("/partidas", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "partidas/partidas.html")
	})
	http.HandleFunc("/partidas/partidanueva.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "partidas/partidanueva.html")
	})
	http.HandleFunc("/crear-partida", partidaHandler.Crear)
	http.HandleFunc("/partidas/partidaconsulta.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "partidas/partidaconsulta.html")
	})
	http.HandleFunc("/consultar-partidas", partidaHandler.ConsultarResumen)

	// Registrar el manejador para obtener los movimientos de una partida
	http.HandleFunc("/obtener-movimientos/", partidaHandler.ObtenerMovimientos)
	http.HandleFunc("/obtener-partida/", partidaHandler.ObtenerDetalle)
	http.HandleFunc("/partidas/actualizar", partidaHandler.Actualizar)
	http.HandleFunc("/partidas/eliminar", partidaHandler.Eliminar)
	http.HandleFunc("/partidas/partidamodificar.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "partidas/partidamodificar.html")
	})
	http.HandleFunc("/partidas/partidamodificar_editar.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "partidas/partidamodificar_editar.html")
	})
	http.HandleFunc("/partidas/partidaeliminar.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "partidas/partidaeliminar.html")
	})

	fmt.Printf("Starting the server on %s...\n", "localhost:3000")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		fmt.Printf("Error al iniciar el servidor: %s\n", err)
	}
}

func ObtenerClientes(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id,nit, nombre FROM contabilidad.clientes order by nombre")
	if err != nil {
		// Manejar el error
		http.Error(w, "Error al obtener los clientes", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Cliente struct {
		Id     int    `json:"id"`
		Nit    string `json:"nit"`
		Nombre string `json:"nombre"`
	}
	var clientes []Cliente

	for rows.Next() {
		var cliente struct {
			Id     int
			Nit    string
			Nombre string
		}
		if err := rows.Scan(&cliente.Id, &cliente.Nit, &cliente.Nombre); err != nil {
			// Manejar el error
		}
		clientes = append(clientes, Cliente{Id: cliente.Id, Nit: cliente.Nit, Nombre: cliente.Nombre})

	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clientes)
}

func ObtenerProveedores(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id,nit, nombre FROM contabilidad.proveedores order by nombre")

	if err != nil {
		// Manejar el error
		http.Error(w, "Error al obtener los proveedores", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Proveedor struct {
		Id     int    `json:"id"`
		Nit    string `json:"nit"`
		Nombre string `json:"nombre"`
	}
	var proveedores []Proveedor

	for rows.Next() {
		var proveedor struct {
			Id     int
			Nit    string
			Nombre string
		}
		if err := rows.Scan(&proveedor.Id, &proveedor.Nit, &proveedor.Nombre); err != nil {
			// Manejar el error
		}
		proveedores = append(proveedores, Proveedor{Id: proveedor.Id, Nit: proveedor.Nit, Nombre: proveedor.Nombre})

	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(proveedores)
}
