import React, { useState } from 'react';

const mockContenido = [
  { nombre: 'carpeta1', esCarpeta: true },
  { nombre: 'user.txt', esCarpeta: false, contenido: 'root,123,administrador\nuser1,pass,grupo1' },
  { nombre: 'archivo1.txt', esCarpeta: false, contenido: 'Este es el contenido del archivo de texto 1 de tu sistema de archivos binario.' },
];

function Explorador() {
  const [archivoSeleccionado, setArchivoSeleccionado] = useState(null);

  return (
    <div style={{ padding: '10px' }}>
      <h2 style={{ color: '#78dce8' }}>Visualizador del Sistema de Archivos</h2>
      
      <div style={{ backgroundColor: '#444', padding: '10px', borderRadius: '4px', margin: '15px 0', fontWeight: 'bold' }}>
        /
      </div>
      <p style={{ color: '#aaa', fontSize: '13px' }}>Navegue entre carpetas o visualice archivos:</p>

      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '30px', marginTop: '20px' }}>
        {mockContenido.map((item, index) => (
          <div key={index} style={cardStyle} onClick={() => !item.esCarpeta && setArchivoSeleccionado(item)}>
            {item.esCarpeta ? (
              <svg width="64" height="64" viewBox="0 0 24 24" fill="#ffd866" stroke="#ffd866">
                <path d="M10 4H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V8c0-1.1-.9-2-2-2h-8l-2-2z"/>
              </svg>
            ) : (
              <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="#fcfcfa" strokeWidth="2">
                <path d="M14 2H6c-1.1 0-1.99.9-1.99 2L4 20c0 1.1.89 2 1.99 2H18c1.1 0 2-.9 2-2V8l-6-6z"/>
                <path d="M14 2v6h6M16 13H8M16 17H8M10 9H8"/>
              </svg>
            )}
            <span style={{ marginTop: '10px', fontSize: '13px' }}>{item.nombre}</span>
          </div>
        ))}
      </div>

      {archivoSeleccionado && (
        <div style={{ marginTop: '40px' }}>
          <h4 style={{ color: '#78dce8' }}>Contenido del archivo: {archivoSeleccionado.nombre}</h4>
          <div style={{
            backgroundColor: '#000',
            border: '1px solid #444',
            borderRadius: '8px',
            padding: '20px',
            fontFamily: 'monospace',
            color: '#a9dc76',
            whiteSpace: 'pre-wrap'
          }}>
            {archivoSeleccionado.contenido}
          </div>
        </div>
      )}
    </div>
  );
}

// 🌟 ESTILOS AGREGADOS CORRECTAMENTE AQUÍ:
const cardStyle = {
  display: 'flex',
  flexDirection: 'column',
  alignItems: 'center',
  backgroundColor: '#1e1e1e',
  padding: '20px',
  borderRadius: '8px',
  cursor: 'pointer',
  width: '110px',
  border: '1px solid #333',
  textAlign: 'center'
};

export default Explorador;