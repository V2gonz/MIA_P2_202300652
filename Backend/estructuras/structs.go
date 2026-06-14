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

// EBR (Extended Boot Record) se utiliza para gestionar las unidades lógicas dentro de una extendida.
type EBR struct {
	Part_mount byte     // Indica si la partición está montada o no
	Part_fit   byte     // Tipo de ajuste de la partición: B, F o W
	Part_start int32    // Byte del disco donde inicia la partición lógica
	Part_s     int32    // Tamaño total de la partición en bytes
	Part_next  int32    // Byte en el que está el próximo EBR. -1 si no hay siguiente
	Part_name  [16]byte  
}