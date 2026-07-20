# Backend E-Commerce - Grupo 8

Este proyecto es la implementación del backend de e-commerce utilizando la tecnología asignada para el Grupo 8: **Go + Gin**.

## Arquitectura y Tecnologías
- **Lenguaje**: Go (Golang)
- **Framework Web**: Gin
- **ORM**: GORM
- **Base de Datos**: PostgreSQL
- **Autenticación**: JWT (JSON Web Tokens) y bcrypt
- **Documentación**: Swagger (swaggo)
- **Otros**: `shopspring/decimal` para el manejo preciso de dinero sin errores de coma flotante.

El proyecto sigue una arquitectura de diseño por capas:
- `controllers/`: Manejo de peticiones HTTP, parseo de DTOs.
- `services/`: Lógica de negocio (ej. validación de stock, cálculo de totales).
- `repositories/`: Interacción directa con la base de datos (PostgreSQL).
- `models/`: Entidades persistentes.
- `dtos/`: Objetos de transferencia para requests y responses.

## Requisitos Previos
- Go 1.21+
- Docker y Docker Compose (opcional, pero recomendado para levantar la DB fácilmente).
- PostgreSQL (si no usas Docker).

## Instrucciones de Ejecución

### Opción 1: Usando Docker Compose (Recomendado)
Levanta tanto la base de datos PostgreSQL como la API de Go automáticamente en contenedores.
```bash
docker-compose up --build
```
La API estará disponible en `http://localhost:8080`.

### Opción 2: Ejecución Local
1. Asegúrate de tener un servidor de PostgreSQL corriendo.
2. Actualiza las credenciales en el archivo `.env` en la raíz del proyecto.
   ```env
   DB_HOST=localhost
   DB_USER=ecommerce_user
   DB_PASSWORD=secretpassword
   DB_NAME=ecommerce_db
   DB_PORT=5432
   JWT_SECRET=your_jwt_secret
   ```
3. Ejecuta la aplicación:
   ```bash
   go run cmd/api/main.go
   ```

## Documentación de la API (Swagger)
Una vez que la aplicación esté corriendo, puedes acceder a la documentación interactiva generada con Swagger en:
[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

## Reglas de Negocio Implementadas
- **Cálculo seguro del total**: El backend calcula de manera autónoma el costo total de un recibo sumando los subtotales, usando el precio real del producto almacenado en la base de datos (y no el del request).
- **Validación de stock**: Antes de crear un recibo, se comprueba la disponibilidad.
- **Transacciones Seguras**: El descuento de stock y la creación de recibos ocurre en una única transacción SQL `(CreateWithTransaction)` bloqueando concurrentemente `(pessimistic locking)` los productos modificados para evitar condiciones de carrera.
- **Protección de Contraseñas**: Contraseñas hasheadas con bcrypt y nunca devueltas en JSON.

## Pruebas
Se pueden realizar pruebas mediante la colección de Postman/Insomnia (ver archivos adjuntos/entregables) o directamente mediante la interfaz de Swagger.
