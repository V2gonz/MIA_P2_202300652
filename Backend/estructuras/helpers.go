package estructuras

import (
    "encoding/binary"
    "os"
    "strings"
)

func BuscarEnCarpeta(file *os.File, sb *Superblock, inodeIdx int32, nombre string) (int32, bool) {
    var inode Inode
    posInodo := sb.S_inode_start + (inodeIdx * sb.S_inode_s)
    file.Seek(int64(posInodo), 0)
    if err := binary.Read(file, binary.BigEndian, &inode); err != nil {
        return -1, false
    }

    for _, bloque := range inode.I_block[:12] {
        if bloque == -1 {
            continue
        }
        posBloque := sb.S_block_start + (bloque * sb.S_block_s)
        file.Seek(int64(posBloque), 0)

        var folderBlock FolderBlock
        if err := binary.Read(file, binary.BigEndian, &folderBlock); err != nil {
            continue
        }

        for _, entry := range folderBlock.B_content {
            if entry.B_inodo == -1 {
                continue
            }
            nombreEntrada := strings.TrimRight(string(entry.B_name[:]), "\x00")
            if nombreEntrada == nombre {
                return entry.B_inodo, true
            }
        }
    }

    return -1, false
}
