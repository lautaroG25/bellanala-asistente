"""Comprueba que lo cargado en PostgreSQL coincide con los Markdown del catálogo."""
import os
import re
from pathlib import Path

import pytest
from dotenv import load_dotenv
from sqlalchemy import URL, create_engine, text

RAIZ = Path(__file__).resolve().parent.parent
CATALOGO = RAIZ / "data" / "catalogo"
load_dotenv(RAIZ / ".env")

ARCHIVOS = {
    ruta.stem: ruta.read_text(encoding="utf-8-sig")
    for ruta in CATALOGO.glob("*.md")
    if not ruta.name.startswith("_")
}


def seccion(contenido, titulo):
    hallado = re.search(rf"^# {titulo}[ \t]*\n(.*?)(?=^# |\Z)", contenido, re.M | re.S)
    return hallado.group(1).strip() if hallado else ""


@pytest.fixture(scope="module")
def db():
    url = URL.create(
        "postgresql+psycopg",
        username=os.environ["POSTGRES_USER"],
        password=os.environ["POSTGRES_PASSWORD"],
        host="127.0.0.1",
        port=int(os.getenv("POSTGRES_PORT", "5433")),
        database=os.environ["POSTGRES_DB"],
    )
    with create_engine(url).connect() as conexion:
        yield conexion


def filas(db, consulta):
    return db.execute(text(consulta)).all()


def test_estan_todos_los_productos(db):
    assert ARCHIVOS, "No hay productos en data/catalogo"
    assert {f.id for f in filas(db, "SELECT id FROM producto")} == set(ARCHIVOS)


def test_los_precios_coinciden(db):
    esperado = {i: int(p) if (p := seccion(c, "Precio")) else None for i, c in ARCHIVOS.items()}
    assert dict(filas(db, "SELECT id, precio FROM producto")) == esperado


def test_las_variantes_coinciden(db):
    esperado = sorted(
        (i, int(precio))
        for i, c in ARCHIVOS.items()
        for precio in re.findall(r"=\s*(\d+)", seccion(c, "Tallas"))
    )
    cargado = sorted((f.producto_id, f.precio) for f in filas(db, "SELECT producto_id, precio FROM variante"))
    assert cargado == esperado


def test_las_imagenes_existen(db):
    rutas = [f.ruta for f in filas(db, "SELECT ruta FROM imagen")]
    assert rutas
    assert [r for r in rutas if not (CATALOGO / r).is_file()] == []
