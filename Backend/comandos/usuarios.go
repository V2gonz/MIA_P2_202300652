package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"

	"proyecto1/Backend/estructuras"
)


func Mkuser(user string, pass string, grp string) error {
	
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa. Debe iniciar sesión primero")
	}

	
	if LoggedUser.Usuario != "root" {
		return fmt.Errorf("error: solo el usuario 'root' tiene permisos para crear usuarios")
	}

	
	if user == "" || pass == "" || grp == "" {
		return fmt.Errorf("error: los parámetros -user, -pass y -grp son obligatorios")
	}

	
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	
	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	if err := binary.Read(file, binary.BigEndian, &sb); err != nil {
		return fmt.Errorf("error al leer el superbloque: %v", err)
	}

	
	var inodeUsers estructuras.Inode
	sizeInode := int32(binary.Size(estructuras.Inode{}))
	posInodo1 := sb.S_inode_start + (1 * sizeInode)

	file.Seek(int64(posInodo1), 0)
	if err := binary.Read(file, binary.BigEndian, &inodeUsers); err != nil {
		return fmt.Errorf("error al leer el inodo de usuarios: %v", err)
	}

	
	posBloqueDatos := sb.S_block_start + (inodeUsers.I_block[0] * 64)
	var fileBlock estructuras.FileBlock

	file.Seek(int64(posBloqueDatos), 0)
	if err := binary.Read(file, binary.BigEndian, &fileBlock); err != nil {
		return fmt.Errorf("error al leer el bloque de datos de usuarios: %v", err)
	}

	contenidoRaw := string(fileBlock.B_content[:])
	contenidoRaw = strings.TrimRight(contenidoRaw, "\x00")

	
	lineas := strings.Split(contenidoRaw, "\n")
	grupoExiste := false
	maxUID := 0

	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}

		campos := strings.Split(linea, ",")
		if len(campos) >= 3 {
			var idActual int
			fmt.Sscanf(campos[0], "%d", &idActual)

			
			if idActual > maxUID {
				maxUID = idActual
			}

			
			if campos[1] == "G" && idActual != 0 && campos[2] == grp {
				grupoExiste = true
			}

			
			if campos[1] == "U" && idActual != 0 && campos[2] == grp && campos[3] == user {
				return fmt.Errorf("error: el usuario '%s' ya existe dentro del grupo '%s'", user, grp)
			}
		}
	}

	
	if !grupoExiste {
		return fmt.Errorf("error: el grupo '%s' no existe en el sistema. Debe crearlo primero con MKGRP", grp)
	}

	
	nuevoUID := maxUID + 1
	nuevaLinea := fmt.Sprintf("%d,U,%s,%s,%s\n", nuevoUID, grp, user, pass)

	
	if len(contenidoRaw)+len(nuevaLinea) > 64 {
		return fmt.Errorf("error: se ha alcanzado el límite de tamaño (64 bytes) del bloque de usuarios")
	}

	
	nuevoContenidoStr := contenidoRaw + nuevaLinea

	
	var nuevoBloque estructuras.FileBlock
	copy(nuevoBloque.B_content[:], []byte(nuevoContenidoStr))

	file.Seek(int64(posBloqueDatos), 0)
	if err := binary.Write(file, binary.BigEndian, nuevoBloque); err != nil {
		return fmt.Errorf("error al escribir el nuevo usuario en el disco: %v", err)
	}

	
	inodeUsers.I_s = int32(len(nuevoContenidoStr))
	inodeUsers.I_mtime = time.Now().Unix()

	file.Seek(int64(posInodo1), 0)
	binary.Write(file, binary.BigEndian, inodeUsers)

	fmt.Printf("¡Usuario '%s' creado exitosamente en el grupo '%s' con el UID: %d!\n", user, grp, nuevoUID)
	return nil
}

func Rmgrp(name string) error {
	
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa")
	}
	if LoggedUser.Usuario != "root" {
		return fmt.Errorf("error: solo el usuario 'root' puede eliminar grupos")
	}
	if name == "" {
		return fmt.Errorf("error: el nombre del grupo es obligatorio")
	}

	
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}
	

	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	binary.Read(file, binary.BigEndian, &sb)

	var inodeUsers estructuras.Inode
	sizeInode := int32(binary.Size(estructuras.Inode{}))
	posInodo1 := sb.S_inode_start + (1 * sizeInode)
	file.Seek(int64(posInodo1), 0)
	binary.Read(file, binary.BigEndian, &inodeUsers)

	
	posBloqueDatos := sb.S_block_start + (inodeUsers.I_block[0] * 64)
	var fileBlock estructuras.FileBlock
	file.Seek(int64(posBloqueDatos), 0)
	binary.Read(file, binary.BigEndian, &fileBlock)

	contenidoRaw := string(fileBlock.B_content[:])
	contenidoRaw = strings.TrimRight(contenidoRaw, "\x00")
	

	lineas := strings.Split(contenidoRaw, "\n")
	grupoModificado := false
	var nuevasLineas []string

	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}

		campos := strings.Split(linea, ",")
		if len(campos) >= 3 && campos[1] == "G" {
			
			if campos[2] == name && campos[0] != "0" {
				campos[0] = "0"  
				grupoModificado = true
			}
		}
		
		nuevasLineas = append(nuevasLineas, strings.Join(campos, ","))
	}

	if !grupoModificado {
		return fmt.Errorf("error: el grupo '%s' no existe o ya fue eliminado", name)
	}

	
	nuevoContenidoStr := strings.Join(nuevasLineas, "\n") + "\n"

	var nuevoBloque estructuras.FileBlock
	copy(nuevoBloque.B_content[:], []byte(nuevoContenidoStr))

	file.Seek(int64(posBloqueDatos), 0)
	binary.Write(file, binary.BigEndian, nuevoBloque)

	
	inodeUsers.I_s = int32(len(nuevoContenidoStr))
	inodeUsers.I_mtime = time.Now().Unix()
	file.Seek(int64(posInodo1), 0)
	binary.Write(file, binary.BigEndian, inodeUsers)

	fmt.Printf("¡Grupo '%s' eliminado (baja lógica) de forma exitosa!\n", name)
	return nil
}


func Rmuser(user string) error {
	
	if !LoggedUser.Activa {
		return fmt.Errorf("error: no hay ninguna sesión activa")
	}
	if LoggedUser.Usuario != "root" {
		return fmt.Errorf("error: solo el usuario 'root' puede eliminar usuarios")
	}
	if user == "" {
		return fmt.Errorf("error: el nombre de usuario es obligatorio")
	}

	
	particionRAM, err := GetMount(LoggedUser.IdParticion)
	if err != nil {
		return err
	}

	
	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco: %v", err)
	}
	defer file.Close()

	
	var sb estructuras.Superblock
	file.Seek(int64(particionRAM.PartStart), 0)
	binary.Read(file, binary.BigEndian, &sb)

	var inodeUsers estructuras.Inode
	sizeInode := int32(binary.Size(estructuras.Inode{}))
	posInodo1 := sb.S_inode_start + (1 * sizeInode)
	file.Seek(int64(posInodo1), 0)
	binary.Read(file, binary.BigEndian, &inodeUsers)

	
	posBloqueDatos := sb.S_block_start + (inodeUsers.I_block[0] * 64)
	var fileBlock estructuras.FileBlock
	file.Seek(int64(posBloqueDatos), 0)
	binary.Read(file, binary.BigEndian, &fileBlock)

	contenidoRaw := string(fileBlock.B_content[:])
	contenidoRaw = strings.TrimRight(contenidoRaw, "\x00")

	
	lineas := strings.Split(contenidoRaw, "\n")
	usuarioModificado := false
	var nuevasLineas []string

	for _, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if linea == "" {
			continue
		}

		campos := strings.Split(linea, ",")
		if len(campos) >= 4 && campos[1] == "U" {
			
			if campos[3] == user && campos[0] != "0" {
				campos[0] = "0" // Cambiar UID a 0  
				usuarioModificado = true
			}
		}
		nuevasLineas = append(nuevasLineas, strings.Join(campos, ","))
	}

	if !usuarioModificado {
		return fmt.Errorf("error: el usuario '%s' no existe o ya fue eliminado", user)
	}

	
	nuevoContenidoStr := strings.Join(nuevasLineas, "\n") + "\n"

	var nuevoBloque estructuras.FileBlock
	copy(nuevoBloque.B_content[:], []byte(nuevoContenidoStr))

	file.Seek(int64(posBloqueDatos), 0)
	binary.Write(file, binary.BigEndian, nuevoBloque)

	inodeUsers.I_s = int32(len(nuevoContenidoStr))
	inodeUsers.I_mtime = time.Now().Unix()
	file.Seek(int64(posInodo1), 0)
	binary.Write(file, binary.BigEndian, inodeUsers)

	fmt.Printf("¡Usuario '%s' eliminado (baja lógica) de forma exitosa!\n", user)
	return nil
}