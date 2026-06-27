package comandos

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
	"bufio"
	"path/filepath"

	"proyecto1/Backend/estructuras"

)


func Mkdisk(size int32, fit string, unit string, path string) error {
	
	if size <= 0 {
		return fmt.Errorf("el tamaño (-size) debe ser mayor a 0")
	}

	// Determinacion del tamaño real  
	var totalSize int32
	unit = strings.ToUpper(unit)
	if unit == "K" {
		totalSize = size * 1024 
	} else {
		totalSize = size * 1024 * 1024  
	}

	
	fit = strings.ToUpper(fit)
	if fit == "" {
		fit = "F" // First Fit  
	} else if fit != "BF" && fit != "FF" && fit != "WF" {
		return fmt.Errorf("ajuste (-fit) no reconocido. Valores válidos: BF, FF, WF")
	}
	
	fitByte := fit[0]
	if fit == "BF" {
		fitByte = 'B'
	} else if fit == "WF" {
		fitByte = 'W'
	} else {
		fitByte = 'F'
	}


	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return fmt.Errorf("error al crear las carpetas de la ruta: %v", err)
	}
	

	// Creacion archivo binario (.mia) 
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("error al crear el archivo de disco: %v", err)
	}
	defer file.Close()

	// Rellenar el archivo con ceros binarios
	buffer := make([]byte, 1024) 
	var bytesEscritos int32 = 0

	for bytesEscritos < totalSize {
		if totalSize-bytesEscritos < 1024 {
			buffer = make([]byte, totalSize-bytesEscritos)
		}
		_, err := file.Write(buffer)
		if err != nil {
			return fmt.Errorf("error al formatear el espacio del disco: %v", err)
		}
		bytesEscritos += int32(len(buffer))
	}

	// Inicializar la estructura del MBR
	var nuevoMBR estructuras.MBR
	nuevoMBR.Mbr_tamano = totalSize // Tamaño total asignado
	nuevoMBR.Dsk_fit = fitByte       // Ajuste del disco

	
	source := rand.NewSource(time.Now().UnixNano())
	r := rand.New(source)
	nuevoMBR.Mbr_dsk_signature = r.Int31() // ID único del disco

	// Fecha actual  
	fechaStr := time.Now().Format("2006-01-02 15:04")
	copy(nuevoMBR.Mbr_fecha_creacion[:], []byte(fechaStr)) // Copiar al arreglo de bytes fijo

	// Inicializar las 4 particiones por defecto con estado '0' (no montadas/vacías)
	for i := 0; i < 4; i++ {
		nuevoMBR.Mbr_partitions[i].Part_status = '0'
		nuevoMBR.Mbr_partitions[i].Part_start = -1
		nuevoMBR.Mbr_partitions[i].Part_s = 0
	}

	
	_, err = file.Seek(0, 0)
	if err != nil {
		return fmt.Errorf("error al posicionarse al inicio del archivo: %v", err)
	}

	var buf bytes.Buffer
	err = binary.Write(&buf, binary.BigEndian, nuevoMBR)
	if err != nil {
		return fmt.Errorf("error al serializar el MBR: %v", err)
	}

	_, err = file.Write(buf.Bytes())
	if err != nil {
		return fmt.Errorf("error al escribir el MBR en el disco: %v", err)
	}

	fmt.Printf("¡Disco creado exitosamente en: %s!\nTamaño: %d bytes.\n", path, totalSize)
	return nil
}



func Rmdisk(path string) error {
	if path == "" {
		return fmt.Errorf("error: el parámetro -path es obligatorio para el comando RMDISK")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("error: el disco en la ruta '%s' no existe", path)
	}

	
	fmt.Printf("¿Seguro de que desea eliminar el disco en '%s'? [S/N]: ", path)
	
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("Error al leer la respuesta en la terminal")
	}
	
	respuesta := strings.TrimSpace(strings.ToLower(scanner.Text()))

	if respuesta != "s" {
		fmt.Println("Operación cancelada. El disco no fue eliminado.")
		return nil
	}

	
	err := os.Remove(path)
	if err != nil {
		return fmt.Errorf("Error al intentar eliminar el archivo de disco: %v", err)
	}

	fmt.Printf("Disco en '%s' eliminado exitosamente del sistema :) \n", path)
	return nil
}