import { useEffect, useState } from 'react'
import axios from 'axios'

function App() {
  const [mahasiswas, setMahasiswas] = useState([])
  const [nama, setNama] = useState('')
  const [nim, setNim] = useState('')
  const [loading, setLoading] = useState(false)

  // 1. Ambil Data dari Backend Go
  const fetchData = async () => {
    try {
      const response = await axios.get('http://localhost:8080/mahasiswa')
      setMahasiswas(response.data)
    } catch (error) {
      console.error("Gagal ambil data:", error)
    }
  }

  useEffect(() => {
    fetchData()
  }, [])

  // 2. Kirim Data ke Backend Go
  const handleSubmit = async (e) => {
    e.preventDefault()
    if (!nama || !nim) return alert("Nama dan NIM harus diisi!")
    
    setLoading(true)
    try {
      await axios.post('http://localhost:8080/mahasiswa', {
        nama: nama,
        nim: nim
      })
      setNama('') 
      setNim('')
      fetchData() // Refresh tabel setelah input
      alert("Data Berhasil Disimpan!")
    } catch (error) {
      alert("Gagal simpan data. Pastikan Backend sudah nyala!")
      console.error(error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={styles.container}>
      <h1 style={styles.title}>Portal Mahasiswa UPNVY</h1>
      
      <div style={styles.card}>
        <h3>Tambah Mahasiswa</h3>
        <form onSubmit={handleSubmit} style={styles.form}>
          <input 
            placeholder="Nama Lengkap" 
            value={nama} 
            onChange={(e) => setNama(e.target.value)} 
            style={styles.input}
          />
          <input 
            placeholder="NIM" 
            value={nim} 
            onChange={(e) => setNim(e.target.value)} 
            style={styles.input}
          />
          <button type="submit" disabled={loading} style={styles.button}>
            {loading ? 'Proses...' : 'Simpan'}
          </button>
        </form>
      </div>

      <div style={styles.card}>
        <table style={styles.table}>
          <thead>
            <tr>
              <th style={styles.th}>NIM</th>
              <th style={styles.th}>Nama</th>
            </tr>
          </thead>
          <tbody>
            {mahasiswas.length > 0 ? mahasiswas.map((m) => (
              <tr key={m.ID}>
                <td style={styles.td}>{m.NIM}</td>
                <td style={styles.td}>{m.Nama}</td>
              </tr>
            )) : (
              <tr><td colSpan="2" style={{textAlign:'center', padding:'20px'}}>Belum ada data.</td></tr>
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

const styles = {
  container: { padding: '40px', backgroundColor: '#f0f2f5', minHeight: '100vh', fontFamily: 'Segoe UI, Tahoma, Geneva, Verdana, sans-serif' },
  title: { textAlign: 'center', color: '#1a1a1a', marginBottom: '30px' },
  card: { backgroundColor: '#fff', padding: '25px', borderRadius: '12px', marginBottom: '20px', boxShadow: '0 4px 12px rgba(0,0,0,0.05)' },
  form: { display: 'flex', gap: '15px' },
  input: { flex: 1, padding: '12px', borderRadius: '6px', border: '1px solid #ddd', fontSize: '16px' },
  button: { padding: '12px 25px', backgroundColor: '#007bff', color: '#fff', border: 'none', borderRadius: '6px', cursor: 'pointer', fontWeight: 'bold' },
  table: { width: '100%', borderCollapse: 'collapse' },
  th: { textAlign: 'left', padding: '15px', borderBottom: '2px solid #f0f0f0', color: '#666' },
  td: { padding: '15px', borderBottom: '1px solid #f0f0f0' }
}

export default App