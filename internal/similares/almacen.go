package similares

import (
	"cmp"
	"context"
	"slices"
	"sync"
)

type Coincidencia struct {
	ID        string
	Similitud float64
}

// Almacen es el puerto de la base vectorial. version identifica el modelo y el
// contenido del catálogo: si algo cambia, se cargan vectores nuevos.
type Almacen interface {
	Cargado(ctx context.Context, version string, cantidad int) (bool, error)
	Cargar(ctx context.Context, version string, ids []string, vectores [][]float64) error
	Buscar(ctx context.Context, version string, vector []float64, limite int) ([]Coincidencia, error)
}

// memoria es el almacén por defecto: no necesita otro servicio.
type memoria struct {
	mu       sync.RWMutex
	version  string
	ids      []string
	vectores [][]float64
}

func (m *memoria) Cargado(_ context.Context, version string, cantidad int) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.version == version && len(m.ids) == cantidad, nil
}

func (m *memoria) Cargar(_ context.Context, version string, ids []string, vectores [][]float64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.version, m.ids, m.vectores = version, ids, vectores
	return nil
}

func (m *memoria) Buscar(_ context.Context, _ string, vector []float64, limite int) ([]Coincidencia, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]Coincidencia, len(m.ids))
	for i, id := range m.ids {
		res[i] = Coincidencia{ID: id, Similitud: coseno(vector, m.vectores[i])}
	}
	slices.SortStableFunc(res, func(a, b Coincidencia) int { return cmp.Compare(b.Similitud, a.Similitud) })
	return res[:min(limite, len(res))], nil
}
