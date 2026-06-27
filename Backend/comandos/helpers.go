package comandos

import (
	"encoding/binary"
	"fmt"
	"os"
	"time"

	"proyecto1/Backend/estructuras"
)

func encontrarLibreBitmap(file *os.File, bitmapStart int32, cantidad int32) int32 {
	bitmapBytes := make([]byte, cantidad)
	file.Seek(int64(bitmapStart), 0)
	if err := binary.Read(file, binary.BigEndian, &bitmapBytes); err != nil {
		return -1
	}

	for idx, b := range bitmapBytes {
		if b == 0 {
			return int32(idx)
		}
	}

	return -1
}

func marcarOcupadoBitmap(file *os.File, bitmapStart int32, indice int32) error {
	file.Seek(int64(bitmapStart+indice), 0)
	if _, err := file.Write([]byte{1}); err != nil {
		return fmt.Errorf("error al marcar bitmap: %v", err)
	}
	return nil
}

func crearDirectorioFisico(file *os.File, sb *estructuras.Superblock, inodoPadre int32, nombreCarpeta string) (int32, error) {
	// 1. Reservar un inodo y un bloque libres
	nuevoInodoIdx := encontrarLibreBitmap(file, sb.S_bm_inode_start, sb.S_inodes_count)
	if nuevoInodoIdx == -1 {
		return -1, fmt.Errorf("error: no hay inodos disponibles para crear el directorio")
	}

	bloqueLibre := encontrarLibreBitmap(file, sb.S_bm_block_start, sb.S_blocks_count)
	if bloqueLibre == -1 {
		return -1, fmt.Errorf("error: no hay bloques disponibles para crear el directorio")
	}

	// 2. Leer el inodo padre
	var inodePadre estructuras.Inode
	posInodoPadre := sb.S_inode_start + (inodoPadre * sb.S_inode_s)
	file.Seek(int64(posInodoPadre), 0)
	if err := binary.Read(file, binary.BigEndian, &inodePadre); err != nil {
		return -1, fmt.Errorf("error al leer el inodo padre: %v", err)
	}

	// 3. Registrar la entrada en el directorio padre
	entradaRegistrada := false
	for i, numBloque := range inodePadre.I_block {
		if numBloque == -1 {
			// Crear un nuevo bloque de carpeta para el padre
			nuevoBloquePadre := encontrarLibreBitmap(file, sb.S_bm_block_start, sb.S_blocks_count)
			if nuevoBloquePadre == -1 {
				return -1, fmt.Errorf("error: no hay bloques libres para el directorio padre")
			}
			if err := marcarOcupadoBitmap(file, sb.S_bm_block_start, nuevoBloquePadre); err != nil {
				return -1, err
			}
			sb.S_free_blocks_count--

			var nuevoFolderBlock estructuras.FolderBlock
			for j := 0; j < 4; j++ {
				nuevoFolderBlock.B_content[j].B_inodo = -1
			}
			copy(nuevoFolderBlock.B_content[0].B_name[:], []byte(nombreCarpeta))
			nuevoFolderBlock.B_content[0].B_inodo = nuevoInodoIdx

			file.Seek(int64(sb.S_block_start+(nuevoBloquePadre*sb.S_block_s)), 0)
			binary.Write(file, binary.BigEndian, nuevoFolderBlock)

			inodePadre.I_block[i] = nuevoBloquePadre
			entradaRegistrada = true
			break
		}

		posBloque := sb.S_block_start + (numBloque * sb.S_block_s)
		file.Seek(int64(posBloque), 0)
		var folderBlock estructuras.FolderBlock
		if err := binary.Read(file, binary.BigEndian, &folderBlock); err != nil {
			return -1, fmt.Errorf("error al leer el bloque carpeta padre: %v", err)
		}

		for j := 0; j < 4; j++ {
			if folderBlock.B_content[j].B_inodo == -1 {
				copy(folderBlock.B_content[j].B_name[:], []byte(nombreCarpeta))
				folderBlock.B_content[j].B_inodo = nuevoInodoIdx

				file.Seek(int64(posBloque), 0)
				binary.Write(file, binary.BigEndian, folderBlock)
				entradaRegistrada = true
				break
			}
		}
		if entradaRegistrada {
			break
		}
	}

	if !entradaRegistrada {
		return -1, fmt.Errorf("error: la carpeta contenedora está llena (no hay entradas libres)")
	}

	// 4. Actualizar el inodo padre
	inodePadre.I_mtime = time.Now().Unix()
	file.Seek(int64(posInodoPadre), 0)
	binary.Write(file, binary.BigEndian, inodePadre)

	// 5. Marcar el inodo y bloque del nuevo directorio como ocupados
	if err := marcarOcupadoBitmap(file, sb.S_bm_inode_start, nuevoInodoIdx); err != nil {
		return -1, err
	}
	sb.S_free_inodes_count--

	if err := marcarOcupadoBitmap(file, sb.S_bm_block_start, bloqueLibre); err != nil {
		return -1, err
	}
	sb.S_free_blocks_count--

	// 6. Crear el nuevo inodo de directorio
	var nuevoInode estructuras.Inode
	nuevoInode.I_uid = LoggedUser.Uid
	nuevoInode.I_gid = 1
	nuevoInode.I_s = 0
	nuevoInode.I_ctime = time.Now().Unix()
	nuevoInode.I_atime = time.Now().Unix()
	nuevoInode.I_mtime = time.Now().Unix()
	nuevoInode.I_type = '0'
	copy(nuevoInode.I_perm[:], []byte("664"))
	for k := 0; k < 15; k++ {
		nuevoInode.I_block[k] = -1
	}
	nuevoInode.I_block[0] = bloqueLibre

	file.Seek(int64(sb.S_inode_start+(nuevoInodoIdx*sb.S_inode_s)), 0)
	binary.Write(file, binary.BigEndian, nuevoInode)

	// 7. Crear el bloque del nuevo directorio
	var nuevoDirBlock estructuras.FolderBlock
	for j := 0; j < 4; j++ {
		nuevoDirBlock.B_content[j].B_inodo = -1
	}
	copy(nuevoDirBlock.B_content[0].B_name[:], []byte("."))
	nuevoDirBlock.B_content[0].B_inodo = nuevoInodoIdx
	copy(nuevoDirBlock.B_content[1].B_name[:], []byte(".."))
	nuevoDirBlock.B_content[1].B_inodo = inodoPadre

	file.Seek(int64(sb.S_block_start+(bloqueLibre*sb.S_block_s)), 0)
	binary.Write(file, binary.BigEndian, nuevoDirBlock)

	// 8. Actualizar primeros libres en el superbloque
	sb.S_firts_ino = encontrarLibreBitmap(file, sb.S_bm_inode_start, sb.S_inodes_count)
	sb.S_first_blo = encontrarLibreBitmap(file, sb.S_bm_block_start, sb.S_blocks_count)

	return nuevoInodoIdx, nil
}
