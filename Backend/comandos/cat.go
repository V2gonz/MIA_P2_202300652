package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"proyecto1/Backend/estructuras"
)


func Cat(rutasArchivos []string) error {
	
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa. Debe iniciar sesión primero")
	}

	if len(rutasArchivos) == 0 {
		return fmt.Errorf("error: el comando CAT requiere al menos un parámetro -file")
	}

	
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	
	file, err := os.Open(particionRAM.Path)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque: %v", err)
	}

	
	for _, ruta := range rutasArchivos {
		if ruta == "" {
			continue
		}

		
		partes := strings.Split(ruta, "/")
		var carpetas []string
		for _, p := range partes {
			p = strings.TrimSpace(p)
			if p != "" {
				carpetas = append(carpetas, p)
			}
		}

		if len(carpetas) == 0 {
			fmt.Printf("-> [Ruta vacía o inválida: %s]\n", ruta)
			continue
		}

		nombreArchivo := carpetas[len(carpetas)-1]
		carpetas = carpetas[:len(carpetas)-1] // Dejar solo las carpetas padres

		// Navegar desde el inodo raíz (0) para buscar el archivo
		var inodoActual int32 = 0
		encontradoPadre := true

		for _, carpeta := range carpetas {
			siguienteInodo, ok := estructuras.BuscarEnCarpeta(file, &sb, inodoActual, carpeta)
			if ok {
				inodoActual = siguienteInodo
			} else {
				encontradoPadre = false
				break
			}
		}

		if !encontradoPadre {
			fmt.Printf("Error: La ruta intermedia para '%s' no existe.\n", ruta)
			continue
		}

		
		inodoArchivoIdx, ok := estructuras.BuscarEnCarpeta(file, &sb, inodoActual, nombreArchivo)
		if !ok {
			fmt.Printf("Error: El archivo '%s' no fue encontrado en la ruta especificada.\n", nombreArchivo)
			continue
		}

		
		var inodeArchivo estructuras.Inode
		posInodo := sb.S_inode_start + (inodoArchivoIdx * sb.S_inode_s)
		file.Seek(int64(posInodo), 0)
		binary.Read(file, binary.BigEndian, &inodeArchivo)

		
		if inodeArchivo.I_type == '0' {
			fmt.Printf("Error: '%s' es un directorio, no un archivo.\n", nombreArchivo)
			continue
		}

		
		var contenidoArchivo strings.Builder

		for _, numBloque := range inodeArchivo.I_block[:12] {  
			if numBloque == -1 {
				continue
			}

			
			posBloque := sb.S_block_start + (numBloque * sb.S_block_s)
			file.Seek(int64(posBloque), 0)
			
			var fileBlock estructuras.FileBlock
			binary.Read(file, binary.BigEndian, &fileBlock)

			
			textoFragmento := strings.TrimRight(string(fileBlock.B_content[:]), "\x00")
			contenidoArchivo.WriteString(textoFragmento)
		}

		
		fmt.Printf("\n--- Contenido de: %s ---\n", ruta)
		fmt.Println(contenidoArchivo.String())
		fmt.Println("-----------------------------------")
	}

	return nil
}