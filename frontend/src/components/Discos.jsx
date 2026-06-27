import React, { useState } from 'react';

// Datos quemados (mock) para probar la interfaz visual de inmediato
const mockDiscos = ['A.mia', 'B.mia', 'C.mia', 'D.mia'];

function Discos() {
  const [discos, setDiscos] = useState(mockDiscos);
  const [nuevoTamano, setNuevoTamano] = useState('');

  const handleCrearDisco = (e) => {
    e.preventDefault();
    if (!nuevoTamano) return;
    const nuevoNombre = `${String.fromCharCode(65 + discos.length)}.mia`;
    setDiscos([...discos, nuevoNombre]);
    setNuevoTamano('');
  };

  return (
    <div style={{ padding: '10px' }}>
      <h2 style={{ color: '#78dce8', marginBottom: '20px' }}>Visualizador del Sistema de Archivos</h2>
      <p style={{ color: '#aaa' }}>Seleccione el disco que desea visualizar o cree uno nuevo:</p>

      {/* Formulario rápido para simular MKDISK */}
      <form onSubmit={handleCrearDisco} style={{ marginBottom: '30px', display: 'flex', gap: '10px' }}>
        <input 
          type="number" 
          placeholder="Tamaño (MB)" 
          value={nuevoTamano}
          onChange={(e) => setNuevoTamano(e.target.value)}
          style={inputStyle}
        />
        <button type="submit" style={btnStyle('#a9dc76', '#000')}>Crear Disco (MKDISK)</button>
      </form>

      {/* Grid de Discos de la Guía */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '30px', marginTop: '20px' }}>
        {discos.map((disco, index) => (
          <div key={index} style={cardStyle} onClick={() => alert(`Disco seleccionado: ${disco}`)}>
            {/* Ícono de Disco en código SVG */}
            <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="#fc9867" strokeWidth="2">
              <path d="M21 21H3V3h12l6 6v12z"/>
              <path d="M18 21v-8H6v8M9 3v5h5V3"/>
            </svg>
            <span style={{ marginTop: '10px', fontSize: '14px', fontWeight: 'bold' }}>{disco}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

// Estilos reutilizables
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
  transition: 'transform 0.2s',
  textAlign: 'center'
};

const inputStyle = { padding: '10px', backgroundColor: '#2d2d2d', border: '1px solid #444', borderRadius: '4px', color: '#fff' };
const btnStyle = (bg, color) => ({ padding: '10px 15px', backgroundColor: bg, color: color, border: 'none', borderRadius: '4px', cursor: 'pointer', fontWeight: 'bold' });

export default Discos;