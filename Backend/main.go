package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"proyecto1/Backend/comandos"
)

type RequestComando struct {
	Comando string `json:"comando"`
}

type ResponseComando struct {
	Output string `json:"output"`
	Error  string `json:"error"`
}

func main() {
	http.HandleFunc("/api/command", handleCommand)

	fmt.Println("Servidor Backend corriendo en http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error al levantar el servidor:", err)
	}
}

func handleCommand(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req RequestComando
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ResponseComando{Error: "JSON inválido"})
		return
	}

	fmt.Printf("Consola recibida:\n%s\n", req.Comando)

	lineas := strings.Split(req.Comando, "\n")
	for _, linea := range lineas {
		lineaLimpia := strings.TrimSpace(linea)
		if lineaLimpia != "" && !strings.HasPrefix(lineaLimpia, "#") {
			procesarComando(lineaLimpia)
		}
	}

	response := ResponseComando{
		Output: "Script procesado en el servidor de forma secuencial.",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func procesarComando(linea string) {
	re := regexp.MustCompile(`[a-zA-Z_][a-zA-Z0-9_]*|-[a-zA-Z_][a-zA-Z0-9_]*(?:\s*=\s*(?:"[^"]*"|[^\s]+))?`)
	coincidencias := re.FindAllString(linea, -1)

	if len(coincidencias) == 0 {
		return
	}

	nombreComando := strings.ToLower(coincidencias[0])
	parametros := make(map[string]string)

	for _, p := range coincidencias[1:] {
		if strings.HasPrefix(p, "-") {
			partes := strings.SplitN(p, "=", 2)
			llave := strings.ToLower(strings.TrimSpace(partes[0]))
			valor := ""
			if len(partes) == 2 {
				valor = strings.TrimSpace(partes[1])
				valor = strings.Trim(valor, "\"")
			}
			parametros[llave] = valor
		}
	}

	switch strings.ToLower(nombreComando) {
	case "execute":
		ejecutarScript(parametros["-path"])

	case "mkdisk":
		var size int
		fmt.Sscanf(parametros["-size"], "%d", &size)
		unit := parametros["-unit"]
		if unit == "" {
			unit = "M"
		}
		fit := parametros["-fit"]
		if fit == "" {
			fit = "FF"
		}

		err := comandos.Mkdisk(int32(size), fit, unit, parametros["-path"])
		if err != nil {
			fmt.Println(err)
		}

	case "rmdisk":
		err := comandos.Rmdisk(parametros["-path"])
		if err != nil {
			fmt.Println(err)
		}

	case "fdisk":
		var size int
		var start int
		fmt.Sscanf(parametros["-size"], "%d", &size)
		fmt.Sscanf(parametros["-start"], "%d", &start)

		typePart := parametros["-type"]
		if typePart == "" {
			typePart = "P"
		}
		unit := parametros["-unit"]
		if unit == "" {
			unit = "K"
		}
		fit := parametros["-fit"]
		if fit == "" {
			fit = "WF"
		}

		err := comandos.Fdisk(int32(size), parametros["-path"], parametros["-name"], unit, typePart, fit)
		if err != nil {
			fmt.Println(err)
		}

	case "mount":
		err := comandos.Mount(parametros["-path"], parametros["-name"])
		if err != nil {
			fmt.Println(err)
		}

	case "unmount":
		idParam := parametros["-id"]
		comandos.Unmount(idParam)

	case "mkfs":
		id := parametros["-id"]
		typeFormat := parametros["-type"]
		if typeFormat == "" {
			typeFormat = "full"
		}

		err := comandos.Mkfs(id, typeFormat)
		if err != nil {
			fmt.Println("Error en MKFS:", err)
		}

	case "login":
		usr := parametros["-usr"]
		pass := parametros["-pass"]
		id := parametros["-id"]

		err := comandos.Login(usr, pass, id)
		if err != nil {
			fmt.Println("Error en LOGIN:", err)
		}

	case "logout":
		err := comandos.Logout()
		if err != nil {
			fmt.Println("Error en LOGOUT:", err)
		}

	case "mkgrp":
		err := comandos.Mkgrp(parametros["-name"])
		if err != nil {
			fmt.Println(err)
		}

	case "rmgrp":
		err := comandos.Rmgrp(parametros["-name"])
		if err != nil {
			fmt.Println(err)
		}

	case "mkuser":
		err := comandos.Mkuser(parametros["-user"], parametros["-pass"], parametros["-grp"])
		if err != nil {
			fmt.Println(err)
		}

	case "rmuser":
		err := comandos.Rmuser(parametros["-user"])
		if err != nil {
			fmt.Println(err)
		}

	case "mkdir":
		_, pExiste := parametros["-p"]
		err := comandos.Mkdir(parametros["-path"], pExiste)
		if err != nil {
			fmt.Println(err)
		}

	case "mkfile":
		var size int
		fmt.Sscanf(parametros["-size"], "%d", &size)
		_, rExiste := parametros["-r"]

		err := comandos.Mkfile(parametros["-path"], rExiste, int32(size), parametros["-cont"])
		if err != nil {
			fmt.Println(err)
		}

	case "cat":
		var archivos []string
		for k, v := range parametros {
			if strings.HasPrefix(k, "-file") {
				archivos = append(archivos, v)
			}
		}

		err := comandos.Cat(archivos)
		if err != nil {
			fmt.Println(err)
		}

	case "rep":
		err := comandos.RepMain(parametros["-name"], parametros["-path"], parametros["-id"])
		if err != nil {
			fmt.Println(err)
		}

	case "pause":
		fmt.Println("Programa en PAUSA. Presiona [ENTER] para continuar...")
		bufio.NewReader(os.Stdin).ReadBytes('\n')

	default:
		fmt.Printf("Error: El comando '%s' no es válido o no está implementado.\n", nombreComando)
	}
}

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
			fmt.Println(lineaLimpia)
		}

		if err == io.EOF {
			break
		}
	}
	fmt.Println("\n>> Finalizó la ejecución del script.")
}