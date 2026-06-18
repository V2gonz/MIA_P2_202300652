package comandos

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"

	"proyecto1/reportes"  
)


func Mkfs(id string, formatType string) error {

	formatType = strings.ToUpper(formatType)
	if formatType == "" {
		formatType = "FULL"
	}
	if formatType != "FULL" {
		return fmt.Errorf("error: tipo de formateo '%s' no reconocido. Solo se soporta FULL", formatType)
	}

	// Recuperar la información desde particion
	particionRAM, err := GetMount(id)
	if err != nil {
		return err
	}

	
	file, err := os.OpenFile(particionRAM.Path, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("error al abrir el disco asociado: %v", err)
	}
	defer file.Close()

	
	sizeSB := int32(binary.Size(estructuras.Superblock{}))
	sizeInode := int32(binary.Size(estructuras.Inode{}))
	sizeBlock := int32(64) 

	numerador := particionRAM.Size - sizeSB
	denominador := 1 + 3 + sizeInode + (3 * sizeBlock)
	n := numerador / denominador 

	if n <= 0 {
		return fmt.Errorf("error: el tamaño de la partición es demasiado pequeño para inicializar EXT2")
	}

	// Instancia y configuracion del Superbloque
	var sb estructuras.Superblock
	sb.S_filesystem_type = 2 
	sb.S_inodes_count = n
	sb.S_blocks_count = 3 * n
	sb.S_free_inodes_count = n - 2  
	sb.S_free_blocks_count = (3 * n) - 2  
	sb.S_mtime = time.Now().Unix()
	sb.S_umtime = 0
	sb.S_mnt_count = 1
	sb.S_magic = 0xEF53  
	sb.S_inode_s = sizeInode
	sb.S_block_s = sizeBlock
	sb.S_firts_ino = 2  
	sb.S_first_blo = 2  

	// Calcular posiciones absolutas
	sb.S_bm_inode_start = particionRAM.Start + sizeSB
	sb.S_bm_block_start = sb.S_bm_inode_start + n
	sb.S_inode_start = sb.S_bm_block_start + (3 * n)
	sb.S_block_start = sb.S_inode_start + (n * sizeInode)

	// Ceros en todo
	file.Seek(int64(particionRAM.Start), 0)
	limpieza := make([]byte, particionRAM.Size)
	file.Write(limpieza)

	// Crear el Inodo Raíz (Inodo 0) 
	var rootInode estructuras.Inode
	rootInode.I_uid = 1  // Usuario root
	rootInode.I_gid = 1  // Grupo root
	rootInode.I_s = 0    
	rootInode.I_ctime = time.Now().Unix()
	rootInode.I_atime = time.Now().Unix()
	rootInode.I_mtime = time.Now().Unix()
	rootInode.I_type = '0' // '0' representa carpeta
	copy(rootInode.I_perm[:], []byte("664")) 
	for i := 0; i < 15; i++ {
		rootInode.I_block[i] = -1
	}
	rootInode.I_block[0] = 0 

	// Bloque de Carpeta Raíz (Bloque 0)
	var rootBlock estructuras.FolderBlock
	// Entrada '.'
	copy(rootBlock.B_content[0].B_name[:], []byte("."))
	rootBlock.B_content[0].B_inodo = 0
	// Entrada '..'
	copy(rootBlock.B_content[1].B_name[:], []byte(".."))
	rootBlock.B_content[1].B_inodo = 0
	// Entrada 'users.txt'
	copy(rootBlock.B_content[2].B_name[:], []byte("users.txt"))
	rootBlock.B_content[2].B_inodo = 1
	// La cuarta entrada queda vacía (-1)
	rootBlock.B_content[3].B_inodo = -1

	// Contenido del archivo de usuarios del sistema
	credsData := "1,G,root\n1,U,root,root,123\n"
	
	// Crear el Inodo de users.txt (Inodo 1) -> Archivo con permisos 664
	var usersInode estructuras.Inode
	usersInode.I_uid = 1
	usersInode.I_gid = 1
	usersInode.I_s = int32(len(credsData))
	usersInode.I_ctime = time.Now().Unix()
	usersInode.I_atime = time.Now().Unix()
	usersInode.I_mtime = time.Now().Unix()
	usersInode.I_type = '1' // '1' representa archivo
	copy(usersInode.I_perm[:], []byte("664"))
	for i := 0; i < 15; i++ {
		usersInode.I_block[i] = -1
	}
	usersInode.I_block[0] = 1 // Apunta al Bloque de Archivo 1

	// Crear el Bloque de Archivo de users.txt (Bloque 1)
	var usersBlock estructuras.FileBlock
	copy(usersBlock.B_content[:], []byte(credsData))

	// Persistencia en disco
	
	// Escribir el Superbloque
	file.Seek(int64(particionRAM.Start), 0)
	binary.Write(file, binary.BigEndian, sb)

	// Escribir Bitmap de Inodos (Ocupados los índices 0 y 1)
	file.Seek(int64(sb.S_bm_inode_start), 0)
	file.Write([]byte{1, 1})  

	// Escribir Bitmap de Bloques (Ocupados los índices 0 y 1)
	file.Seek(int64(sb.S_bm_block_start), 0)
	file.Write([]byte{1, 1})  

	// Escribir la Tabla de Inodos (Inodo 0 e Inodo 1)
	file.Seek(int64(sb.S_inode_start), 0)
	binary.Write(file, binary.BigEndian, rootInode)
	binary.Write(file, binary.BigEndian, usersInode)

	// Escribir la Tabla de Bloques (Bloque Carpeta 0 y Bloque Archivo 1)
	file.Seek(int64(sb.S_block_start), 0)
	binary.Write(file, binary.BigEndian, rootBlock) // Escribe el bloque de la carpeta raíz (64 bytes)
	
	file.Seek(int64(sb.S_block_start+sizeBlock), 0)
	binary.Write(file, binary.BigEndian, usersBlock) // Escribe el bloque de contenido de texto (64 bytes)

	fmt.Printf("¡Partición con ID '%s' formateada con EXT2 exitosamente!\nEstructuras creadas: %d inodos y %d bloques.\n", id, n, 3*n)
	return nil
}