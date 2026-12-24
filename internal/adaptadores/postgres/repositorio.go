// Package postgres implementa catalogo.Repositorio sobre las tablas que crea Liquibase.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lautaroG25/bellanala-asistente/internal/catalogo"
)

type Repositorio struct{ pool *pgxpool.Pool }

func Nuevo(pool *pgxpool.Pool) *Repositorio { return &Repositorio{pool: pool} }

func (r *Repositorio) Productos(ctx context.Context) ([]catalogo.Producto, error) {
	filas, err := r.pool.Query(ctx,
		`SELECT id, nombre, categoria, resumen, descripcion, precio FROM producto ORDER BY orden, id`)
	if err != nil {
		return nil, fmt.Errorf("leer productos: %w", err)
	}
	defer filas.Close()

	var productos []catalogo.Producto
	posicion := map[string]int{}
	for filas.Next() {
		var p catalogo.Producto
		if err := filas.Scan(&p.ID, &p.Nombre, &p.Categoria, &p.Resumen, &p.Descripcion, &p.Precio); err != nil {
			return nil, fmt.Errorf("leer producto: %w", err)
		}
		posicion[p.ID] = len(productos)
		productos = append(productos, p)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer productos: %w", err)
	}

	variantes, err := r.pool.Query(ctx,
		`SELECT producto_id, etiqueta, precio FROM variante ORDER BY producto_id, posicion`)
	if err != nil {
		return nil, fmt.Errorf("leer variantes: %w", err)
	}
	defer variantes.Close()
	for variantes.Next() {
		var id string
		var v catalogo.Variante
		if err := variantes.Scan(&id, &v.Etiqueta, &v.Precio); err != nil {
			return nil, fmt.Errorf("leer variante: %w", err)
		}
		if i, ok := posicion[id]; ok {
			productos[i].Variantes = append(productos[i].Variantes, v)
		}
	}
	return productos, variantes.Err()
}
