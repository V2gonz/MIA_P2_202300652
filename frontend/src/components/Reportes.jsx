import React, { useState } from 'react';

const listaReportes = ['Disk (MBR)', 'Bloques', 'Inodos', 'Bit map Inodos', 'Bit map bloques', 'Tree (Estructura completos)'];

function Reportes() {
  const [reporteActivo, setReporteActivo] = useState('Disk (MBR)');

  return (
    <div style={{ padding: '10px' }}>
      <h2 style={{ color: '#78dce8', marginBottom: '20px' }}>Reportes del Sistema</h2>
      
      {/* Botones selectores de reportes */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '10px', marginBottom: '30px' }}>
        {listaReportes.map((rep) => (
          <button 
            key={rep} 
            onClick={() => setReporteActivo(rep)}
            style={{
              padding: '8px 12px',
              backgroundColor: reporteActivo === rep ? '#ff6188' : '#2d2d2d',
              color: reporteActivo === rep ? '#000' : '#fff',
              border: 'none',
              borderRadius: '4px',
              cursor: 'pointer',
              fontSize: '13px',
              fontWeight: 'bold'
            }}
          >
            {rep}
          </button>
        ))}
      </div>

      {/* Contenedor Gráfico Interactivo simulado */}
      <div style={{ 
        backgroundColor: '#fff', 
        color: '#000', 
        padding: '30px', 
        borderRadius: '8px', 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center',
        minHeight: '200px'
      }}>
        {reporteActivo === 'Disk (MBR)' ? (
          <table style={{ borderCollapse: 'collapse', width: '80%', textAlign: 'center' }}>
            <tbody>
              <tr>
                <td style={{ border: '2px solid #000', padding: '20px', backgroundColor: '#e0e0e0' }}><b>MBR</b></td>
                <td style={{ border: '2px solid #000', padding: '20px', backgroundColor: '#a9dc76' }}><b>part1</b><br/>primaria</td>
                <td style={{ border: '2px solid #000', padding: '20px', backgroundColor: '#ffd866' }}><b>libre</b></td>
              </tr>
            </tbody>
          </table>
        ) : (
          <div style={{ color: '#666', fontStyle: 'italic' }}>
            [ Renderizado Gráfico de Graphviz para el reporte: "{reporteActivo}" ]
          </div>
        )}
      </div>
    </div>
  );
}

export default Reportes;