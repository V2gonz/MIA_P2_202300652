package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"proyecto1/reportes"  
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("      CLI - SISTEMA DE ARCHIVOS EXT2 (MIA)       ")
	fmt.Println("==================================================")
	fmt.Println(" Escribe tus comandos o 'exit' para salir.")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\n>>> ")
		if !scanner.Scan() {
			break
		}

		linea := scanner.Text()
		lineaLimpia := strings.TrimSpace(linea)

		// 1. Ignorar líneas vacías o comentarios (#)
		if lineaLimpia == "" || strings.HasPrefix(lineaLimpia, "#") {
			if strings.HasPrefix(lineaLimpia, "#") {
				fmt.Println(lineaLimpia) // Imprimir el comentario en consola
			}
			continue
		}

		// 2. Salir de la aplicación
		if strings.ToLower(lineaLimpia) == "exit" {
			fmt.Println("Saliendo del sistema... ¡Hasta pronto!")
			break
		}

		// 3. Procesar el comando ingresado
		procesarComando(lineaLimpia)
	}
}

// procesarComando analiza el nombre del comando y extrae sus parámetros mapeados
func procesarComando(linea string) {
	// Expresión regular para separar el comando y sus parámetros respetando comillas si hay espacios
	// Encuentra coincidencias como: -path="/home/user/mio" o -size=10 o -r
	re := regexp.MustCompile(`[a-zA-Z_][a-zA-Z0-9_]*|-[a-zA-Z_][a-zA-Z0-9_]*(?:\s*=\s*(?:"[^"]*"|[^\s]+))?`)
	coincidencias := re.FindAllString(linea, -1)

	if len(coincidencias) == 0 {
		return
	}

	// El primer elemento siempre es el nombre del comando (ej: mkdisk, fdisk, mount...)
	nombreComando := strings.ToLower(coincidencias[0])
	
	// Mapa para almacenar los parámetros en formato llave -> valor
	parametros := make(map[string]string)

	// Llenar el mapa recorriendo el resto de elementos
	for _, p := range coincidencias[1:] {
		if strings.HasPrefix(p, "-") {
			partes := strings.SplitN(p, "=", 2)
			llave := strings.ToLower(strings.TrimSpace(partes[0]))
			valor := ""
			if len(partes) == 2 {
				valor = strings.TrimSpace(partes[1])
				// Quitar comillas si el valor venía encerrado en ellas
				valor = strings.Trim(valor, "\"")
			}
			parametros[llave] = valor
		}
	}

	// switch para derivar el flujo a la función del backend correspondiente
	switch nombreComando {
	case "execute":
		ejecutarScript(parametros["-path"])

	case "mkdisk":
		var size int
		fmt.Sscanf(parametros["-size"], "%d", &size)
		unit := parametros["-unit"]
		if unit == "" { unit = "M" }
		fit := parametros["-fit"]
		if fit == "" { fit = "FF" }
		
		err := comandos.Mkdisk(int32(size), parametros["-path"], unit, fit)
		if err != nil { fmt.Println(err) }

	case "rmdisk":
		err := comandos.Rmdisk(parametros["-path"])
		if err != nil { fmt.Println(err) }

	case "fdisk":
		var size int
		var start int // Si manejas start fijo, si no omitir
		fmt.Sscanf(parametros["-size"], "%d", &size)
		fmt.Sscanf(parametros["-start"], "%d", &start)
		
		typePart := parametros["-type"]
		if typePart == "" { typePart = "P" }
		unit := parametros["-unit"]
		if unit == "" { unit = "K" }
		fit := parametros["-fit"]
		if fit == "" { fit = "WF" }

		err := comandos.Fdisk(int32(size), parametros["-path"], parametros["-name"], unit, typePart, fit)
		if err != nil { fmt.Println(err) }

	case "mount":
		err := comandos.Mount(parametros["-path"], parametros["-name"])
		if err != nil { fmt.Println(err) }

	case "mkfs":
		err := comandos.Mkfs(parametros["-id"], parametros["-type"])
		if err != nil { fmt.Println(err) }

	case "login":
		err := comandos.Login(parametros["-user"], parametros["-pass"], parametros["-id"])
		if err != nil { fmt.Println(err) }

	case "logout":
		err := comandos.Logout()
		if err != nil { fmt.Println(err) }

	case "mkgrp":
		err := comandos.Mkgrp(parametros["-name"])
		if err != nil { fmt.Println(err) }

	case "rmgrp":
		err := comandos.Rmgrp(parametros["-name"])
		if err != nil { fmt.Println(err) }

	case "mkuser":
		err := comandos.Mkuser(parametros["-user"], parametros["-pass"], parametros["-grp"])
		if err != nil { fmt.Println(err) }

	case "rmuser":
		err := comandos.Rmuser(parametros["-user"])
		if err != nil { fmt.Println(err) }

	case "mkdir":
		// Evaluar parámetro flag (si existe la llave -r sin o con contenido se asume true)
		_, rExiste := parametros["-r"]
		err := comandos.Mkdir(parametros["-path"], rExiste)
		if err != nil { fmt.Println(err) }

	case "mkfile":
		var size int
		fmt.Sscanf(parametros["-size"], "%d", &size)
		_, rExiste := parametros["-r"]
		
		err := comandos.Mkfile(parametros["-path"], rExiste, int32(size), parametros["-cont"])
		if err != nil { fmt.Println(err) }

	case "rep":
		err := comandos.RepMain(parametros["-name"], parametros["-path"], parametros["-id"])
		if err != nil { fmt.Println(err) }

	default:
		fmt.Printf("Error: El comando '%s' no es válido o no está implementado.\n", nombreComando)
	}
}

// ejecutarScript lee un archivo plano de texto línea por línea (.mia)
func ejecutarScript(rutaScript string) {
	if rutaScript == "" {
		fmt.Println("Error: El parámetro -path es obligatorio para el comando execute")
		return
	}

	file, err := os.Open(rutaScript)
	if err != nil {
		fmt.Printf("Error al abrir el archivo de script: %v\n", err)
		return
	}
	defer file.Close()

	fmt.Printf(">> Iniciando la ejecución del script en: %s\n", rutaScript)
	reader := bufio.NewReader(file)

	for {
		linea, err := reader.ReadString('\n')
		lineaLimpia := strings.TrimSpace(linea)

		if lineaLimpia != "" && !strings.HasPrefix(lineaLimpia, "#") {
			fmt.Printf("\n[Script Exec] Ejecutando: %s\n", lineaLimpia)
			procesarComando(lineaLimpia)
		} else if strings.HasPrefix(lineaLimpia, "#") {
			fmt.Println(lineaLimpia) // Mostrar comentarios del script
		}

		if err == io.EOF {
			break
		}
	}
	fmt.Println("\n>> Finalizó la ejecución del script.")
}