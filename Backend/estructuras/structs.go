package estructuras

type Partition struct {
	Part_status      byte     
	Part_type        byte     // P (Primaria), E (Extendida), L (Lógica)
	Part_fit         byte     // B (Best), F (First) o W (Worst)
	Part_start       int32    // Byte inicio particion 
	Part_s           int32    // Bytes tamaño total
	Part_name        [16]byte // Nombre de la partición  
	Part_correlative int32    // Correlativo de la partición
	Part_id          [4]byte  // ID 
}

// MBR (Master Boot Record) 
type MBR struct {
	Mbr_tamano         int32        // Tamaño total del disco en bytes
	Mbr_fecha_creacion [16]byte    
	Mbr_dsk_signature  int32        // Número random único que identifica al disco
	Dsk_fit            byte         // Tipo de ajuste del disco: B, F o W
	Mbr_partitions     [4]Partition // Estructura con información de las 4 particiones fijas
}

// EBR (Extended Boot Record) 
type EBR struct {
	Part_status byte
	Part_mount byte      
	Part_fit   byte     // B, F o W
	Part_start int32     
	Part_s     int32    // Tamaño total en bytes
	Part_next  int32    // Byte en el que está el próximo EBR. -1 si no hay siguiente
	Part_name  [16]byte  
}

type Superblock struct {
	S_filesystem_type   int32 // Identificador del sistema de archivos (2 para EXT2)
	S_inodes_count      int32  
	S_blocks_count      int32 
	S_free_blocks_count int32 
	S_free_inodes_count int32 
	S_mtime             int64 // Última fecha en que el sistema fue montado
	S_umtime            int64 // Última fecha en que el sistema fue desmontado
	S_mnt_count         int32 // Veces q se ha montado el sistema
	S_magic             int32 // Valor mágico que identifica al sistema 
	S_inode_s           int32 // Tamaño de inodo
	S_block_s           int32 // Tamaño de bloque
	S_firts_ino         int32 // Primer inodo libre
	S_first_blo         int32 // Primer bloque libre
	S_bm_inode_start    int32 // Byte de inicio del bitmap de inodos
	S_bm_block_start    int32 // Byte de inicio del bitmap de bloques
	S_inode_start       int32 // Byte de inicio de la tabla de inodos
	S_block_start       int32 // Byte de inicio de la tabla de bloques
}


// Inode 
type Inode struct {
	I_uid   int32     // UID del usuario propietario
	I_gid   int32     // GID del grupo propietario
	I_s     int32     // Tamaño del archivo en bytes
	I_atime int64     // Última fecha en que se leyó el inodo 
	I_ctime int64     // Fecha creación del inodo
	I_mtime int64     // Última fecha de modificación
	I_block [15]int32 // Array de apuntadores a bloques
	I_type  byte      // Tipo: '0' = Carpeta, '1' = Archivo
	I_perm  [3]byte   // Permisos en formato octal 
}


type FolderContent struct {
	B_name  [12]byte  
	B_inodo int32     
}


type FolderBlock struct {
	B_content [4]FolderContent  
}


type FileBlock struct {
	B_content [64]byte  
}


type PointerBlock struct {
	B_pointers [16]int32  
}

type Session struct {
	Activa      bool
	Usuario     string
	IdParticion string
	Uid         int32
	Gid         int32
}