# Keylice API
Keylice  es un software para administrar licencias de software. El enfoque es validar que una licencia es valida y vigente ya sea de forma permanente o constante.

## Objetivo
El principal objetivo de este software es administrar y validar las licencias de un POS y un sistema de gimnasio los cuales son software de escritorio, actualmente la licencia de ese software es permanente, se requiere una unica validacion para poder hacer uso de el.

## Alcance
- El sistema debe permitir registrar varios productos.
- El sistema debe permitir crear, editar, eliminar y listar las licencias de cada producto.
- El sistema debe permitir validar licencias, esto incluye verificar que la licencia es valida y esta vigente.
- El sistema debe permitir validar licencias de tipo permanente o por periodos, ademas de permitir validaciones constantes, esto para cuando una licencia debe verificarse multiples veces durante su ciclo de vida.

## Tipos de validación

- Offline Signed: la licencia es emitida y firmada por Keylice. El software cliente valida la firma localmente sin necesidad de conexión a internet.

- Online Periodic: el software cliente consulta periódicamente a Keylice para verificar que la licencia sigue siendo válida y vigente.

## Activaciones

El sistema debe permitir asociar una licencia a uno o varios dispositivos mediante un fingerprint único.

## Entidades

- Product
- License
- Activation
- License Event

## Patrones de acceso

- Obtener producto
- Listar productos
- Obtener licencia por ID
- Obtener licencia por clave
- Listar licencias de un producto
- Activar licencia
- Obtener activaciones
- Registrar eventos

## Stack
- Golang
- AWS Dynamo DB
- AWS API Gateway
- AWS Lambda
- AWS Cognito
- AWS SAM
- GitHub Actions
- Arquitectura Hexagonal

## Autenticación y Autorización

Keylice distingue dos tipos de consumidores:

### Administración

La administración del sistema se realizará mediante una aplicación web desarrollada con React y Vite.

Los endpoints administrativos estarán protegidos mediante autenticación basada en JWT emitidos por Amazon Cognito.

#### Funcionalidades protegidas

* Gestión de productos.
* Gestión de licencias.
* Revocación de licencias.
* Consulta de activaciones.
* Consulta de eventos y auditoría.

#### Flujo de autenticación

```text
Administrador
    ↓
Amazon Cognito
    ↓
JWT
    ↓
API Gateway Authorizer
    ↓
Lambda
```

Solo usuarios autenticados podrán acceder a los endpoints administrativos.

### Aplicaciones Cliente

Las aplicaciones de escritorio (POS, Gym Manager y futuros productos) no requieren autenticación de usuario.

La comunicación con Keylice se realizará mediante endpoints públicos diseñados específicamente para activación y validación de licencias.

#### Funcionalidades disponibles

* Activación de licencias.
* Validación de licencias.
* Consulta de estado de activación.

La autorización de estas operaciones estará basada en:

* Existencia de la licencia.
* Estado de la licencia.
* Tipo de licencia.
* Producto asociado.
* Fingerprint del dispositivo.
* Firma criptográfica de la licencia.

El sistema no dependerá de usuarios autenticados para permitir la validación de licencias desde aplicaciones cliente.

## Seguridad

### Licencias Firmadas

Las licencias emitidas por Keylice serán firmadas criptográficamente utilizando Ed25519.

Las aplicaciones cliente validarán localmente la firma para garantizar:

* Integridad de la licencia.
* Autenticidad de la licencia.
* Funcionamiento offline cuando sea requerido.

La clave privada permanecerá exclusivamente en la infraestructura de Keylice.

La clave pública será distribuida junto con las aplicaciones cliente.

### Vinculación a Dispositivo

Las licencias podrán asociarse a un dispositivo específico mediante un fingerprint generado a partir de características de hardware.

Durante la validación se verificará que el fingerprint almacenado en la licencia coincida con el dispositivo que intenta utilizarla.

### Protección de API

Los endpoints públicos estarán protegidos mediante:

* HTTPS obligatorio.
* AWS API Gateway.
* AWS WAF.
* Rate limiting.
* Throttling configurado en API Gateway.

### Prevención de Abuso

Dado que las aplicaciones cliente operan en dispositivos controlados por los usuarios finales, se asume que cualquier dato almacenado localmente puede ser inspeccionado o extraído.

Por esta razón, la seguridad no se basa en secretos embebidos en las aplicaciones cliente, sino en la validación de reglas de negocio y licencias emitidas por Keylice.

### Rate Limiting

Se configurarán límites de consumo para prevenir:

* Ataques de denegación de servicio.
* Consumo excesivo de recursos.
* Incrementos inesperados de costos en AWS.

### Auditoría

Keylice registrará eventos relevantes del sistema, incluyendo:

* Creación de licencias.
* Revocación de licencias.
* Activaciones.
* Validaciones.
* Errores de validación.

Estos registros permitirán monitorear el uso del sistema y detectar posibles abusos o comportamientos anómalos.

### Principio de Seguridad

Keylice asume que las aplicaciones cliente no pueden considerarse entornos confiables.

La autorización de operaciones se basará en la validación de licencias, firmas criptográficas y reglas de negocio, evitando depender de secretos distribuidos en los clientes.
