import React, { useState } from 'react';
import axios from 'axios';

function Login() {
  const [idParticion, setIdParticion] = useState('');
  const [usuario, setUsuario] = useState('');
  const [password, setPassword] = useState('');
  const [mensaje, setMensaje] = useState('');

  const handleSubmit = async (e) => {
    e.preventDefault();
    setMensaje('');

    try {
        
      const response = await axios.post('http://localhost:8080/api/login', {
        id: idParticion,
        usr: usuario,
        pass: password
      });
      
      setMensaje(`¡Conectado con éxito!`);
    } catch (error) {
      setMensaje(`Error al conectar con el servicio.`);
    }
  };

  return (
    <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', marginTop: '50px' }}>
      <div style={{
        backgroundColor: '#1e1e1e',
        padding: '30px',
        borderRadius: '8px',
        boxShadow: '0 4px 15px rgba(0,0,0,0.5)',
        width: '100%',
        maxWidth: '400px'
      }}>
        <h2 style={{ textAlign: 'center', marginBottom: '25px', color: '#78dce8' }}>Login</h2>
        
        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>
          
          <div style={{ display: 'flex', flexDirection: 'column', gap: '5px' }}>
            <label style={{ fontSize: '14px', color: '#ab9df2' }}>ID Partición:</label>
            <input 
              type="text" 
              value={idParticion} 
              onChange={(e) => setIdParticion(e.target.value)}
              placeholder="Ej. 341A"
              style={inputStyle}
              required
            />
          </div>

          <div style={{ display: 'flex', flexDirection: 'column', gap: '5px' }}>
            <label style={{ fontSize: '14px', color: '#ab9df2' }}>Usuario:</label>
            <input 
              type="text" 
              value={usuario} 
              onChange={(e) => setUsuario(e.target.value)}
              placeholder="Ej. root"
              style={inputStyle}
              required
            />
          </div>

          <div style={{ display: 'flex', flexDirection: 'column', gap: '5px' }}>
            <label style={{ fontSize: '14px', color: '#ab9df2' }}>Contraseña:</label>
            <input 
              type="password" 
              value={password} 
              onChange={(e) => setPassword(e.target.value)}
              placeholder="********"
              style={inputStyle}
              required
            />
          </div>

          <button type="submit" style={{
            backgroundColor: '#007bff',
            color: '#fff',
            padding: '12px',
            border: 'none',
            borderRadius: '4px',
            cursor: 'pointer',
            fontWeight: 'bold',
            marginTop: '10px',
            fontSize: '16px'
          }}>
            Submit
          </button>
        </form>

        {mensaje && (
          <div style={{ marginTop: '20px', textAlign: 'center', fontFamily: 'monospace' }}>
            {mensaje}
          </div>
        )}
      </div>
    </div>
  );
}

const inputStyle = {
  padding: '10px',
  backgroundColor: '#2d2d2d',
  border: '1px solid #444',
  borderRadius: '4px',
  color: '#fff',
  fontSize: '15px',
  outline: 'none'
};

export default Login;