# Definicion del Proyecto: Plataforma Interna de E-learning

## 1. Descripcion del proyecto

El proyecto consiste en definir y posteriormente construir una plataforma interna de e-learning orientada a inducciones, capacitaciones y evaluaciones sobre herramientas, tecnologias, procesos y conocimientos utilizados dentro de la empresa.

La plataforma permitira administrar cursos, organizar su contenido en modulos, asociar materiales de aprendizaje, crear cuestionarios o evaluaciones, inscribir Developers, permitir autoinscripcion en cursos disponibles, registrar intentos de cuestionarios, calcular calificaciones y dar seguimiento al progreso individual y por curso.

El sistema estara dirigido a tres roles principales:

- Administrador.
- Engineer Manager.
- Developer.

La autenticacion se realizara mediante Logto. El backend sera desarrollado en Go bajo arquitectura hexagonal, el frontend en React con Vite y TypeScript, y la persistencia de datos se realizara en PostgreSQL.

Este documento define el alcance funcional, reglas de negocio, requisitos, flujos, metricas, modelo conceptual y decisiones necesarias para guiar etapas posteriores de diseno tecnico y desarrollo.

## 2. Problema que se busca resolver

La empresa necesita centralizar y estandarizar sus procesos internos de induccion y capacitacion tecnica. Sin una plataforma dedicada, el conocimiento puede quedar distribuido en documentos aislados, sesiones informales o herramientas no integradas, dificultando:

- La trazabilidad del progreso de los Developers.
- La medicion objetiva del aprendizaje.
- La reutilizacion de materiales de capacitacion.
- La gestion de cursos por parte de Administradores y Engineer Managers.
- La identificacion de brechas de conocimiento.
- La visibilidad sobre cursos, calificaciones e intentos de evaluacion.

El sistema busca resolver esta necesidad mediante una plataforma interna que permita gestionar contenido, asignar o habilitar cursos, evaluar conocimientos y consultar metricas de aprendizaje.

## 3. Objetivo general

Definir y construir una plataforma interna de e-learning que permita gestionar cursos, modulos, materiales, evaluaciones, inscripciones, progreso, calificaciones y metricas de capacitacion para Developers dentro de la empresa, con autenticacion mediante Logto y roles diferenciados de operacion.

## 4. Objetivos especificos

- Permitir que Administradores y Engineer Managers creen y gestionen cursos internos.
- Permitir la organizacion de cursos en modulos y materiales.
- Permitir la creacion y gestion de cuestionarios o evaluaciones asociadas al aprendizaje.
- Permitir que Administradores y Engineer Managers inscriban Developers en cursos.
- Permitir que Developers se autoinscriban en cursos disponibles.
- Registrar el progreso de los Developers en los cursos.
- Registrar intentos de cuestionarios por Developer.
- Calcular la calificacion considerada de un cuestionario a partir del mayor resultado obtenido entre los intentos realizados.
- Proveer metricas por Developer.
- Proveer metricas por curso.
- Integrar la autenticacion y control de identidad con Logto.
- Mantener una base funcional clara para etapas posteriores de arquitectura tecnica, desarrollo, pruebas y despliegue.

## 5. Alcance

El alcance funcional inicial incluye:

- Login y autenticacion mediante Logto.
- Reconocimiento de roles dentro del sistema.
- Gestion de cursos.
- Asignacion de un propietario unico por curso.
- Asociacion de Administradores o Engineer Managers como editores de cursos.
- Gestion de modulos dentro de cursos.
- Gestion de materiales dentro de cursos o modulos.
- Gestion de cuestionarios y evaluaciones.
- Definicion de numero maximo de intentos por cuestionario.
- Inscripcion de Developers por parte de Administradores y Engineer Managers.
- Autoinscripcion de Developers en cursos disponibles.
- Restriccion para evitar que un Administrador o Engineer Manager asociado a un curso se inscriba como estudiante en ese mismo curso.
- Registro de intentos de cuestionarios.
- Registro y consulta de progreso.
- Registro y consulta de calificaciones.
- Consulta de metricas por Developer.
- Consulta de metricas por curso.

## 6. Fuera de alcance

Para esta etapa quedan fuera de alcance:

- Desarrollo de codigo.
- Diseno de endpoints REST, GraphQL u otro contrato de API.
- Definicion de tablas de base de datos, columnas, indices o migraciones.
- Definicion de estructura concreta de carpetas.
- Diseno visual detallado de interfaz.
- Wireframes de alta fidelidad.
- Integracion con proveedores externos distintos de Logto.
- Gamificacion, insignias, rankings o recompensas.
- Certificados de finalizacion.
- Notificaciones por correo, Slack u otros canales.
- Procesamiento avanzado de archivos multimedia.
- Recomendaciones automaticas de cursos.
- Integracion con HRIS, LMS externos o sistemas de gestion de talento.
- Analitica avanzada predictiva.
- Multiempresa o multitenancy, salvo que sea definido posteriormente.
- Aplicacion movil nativa.

## 7. Actores y roles

### Administrador

Actor con permisos amplios sobre la plataforma. Puede crear cursos, gestionar contenido, asociar editores e inscribir Developers en cursos.

### Engineer Manager

Actor con capacidad de crear cursos, gestionar cursos donde participe como propietario o editor, e inscribir Developers segun las reglas definidas. Su alcance exacto frente al Administrador requiere confirmacion en decisiones pendientes.

### Developer

Actor principal como estudiante. Puede consultar cursos disponibles, autoinscribirse, consumir materiales, realizar cuestionarios dentro del limite de intentos y consultar su progreso y calificaciones, sujeto a las reglas de visibilidad que se definan.

## 8. Matriz general de permisos

| Funcionalidad | Administrador | Engineer Manager | Developer |
|---|---:|---:|---:|
| Autenticarse en el sistema | Si | Si | Si |
| Crear cursos | Si | Si | No |
| Ser propietario de un curso | Si | Si | No definido |
| Ser editor asociado a un curso | Si | Si | No |
| Modificar contenido de curso propio | Si | Si | No |
| Modificar contenido de curso donde es editor | Si | Si | No |
| Gestionar modulos de curso propio o asociado | Si | Si | No |
| Gestionar materiales de curso propio o asociado | Si | Si | No |
| Gestionar cuestionarios de curso propio o asociado | Si | Si | No |
| Inscribir Developers en cursos | Si | Si | No |
| Autoinscribirse en cursos disponibles | No definido | No definido | Si |
| Inscribirse como estudiante en curso donde es propietario o editor | No | No | No aplica |
| Realizar cuestionarios como estudiante | No definido | No definido | Si |
| Consultar progreso propio | No definido | No definido | Si |
| Consultar calificaciones propias | No definido | No definido | Si |
| Consultar metricas por Developer | Si | Si, alcance pendiente | No definido |
| Consultar metricas por curso | Si | Si, alcance pendiente | No definido |

Notas:

- La matriz refleja reglas confirmadas y ambiguedades identificadas.
- Los permisos marcados como "No definido" deben resolverse antes del diseno detallado.
- No se asume que Administradores o Engineer Managers puedan actuar como estudiantes en cursos donde no esten asociados, salvo decision posterior.

## 9. Funcionalidades

### Autenticacion y acceso

- Login mediante Logto.
- Identificacion del usuario autenticado.
- Reconocimiento de rol dentro del sistema.
- Control de acceso segun rol y relacion con el curso.

### Gestion de cursos

- Creacion de cursos por Administradores y Engineer Managers.
- Definicion de un propietario unico para cada curso.
- Asociacion de varios Administradores o Engineer Managers como editores.
- Modificacion del contenido por parte del propietario o editores asociados.
- Disponibilidad del curso para inscripcion o autoinscripcion, segun reglas que deben confirmarse.

### Gestion de modulos

- Creacion, modificacion y organizacion de modulos dentro de un curso.
- Asociacion de modulos a cursos.
- Uso de modulos como unidades de organizacion del aprendizaje.

### Gestion de materiales

- Creacion, modificacion o asociacion de materiales de aprendizaje.
- Vinculacion de materiales con cursos o modulos, segun se defina posteriormente.
- Disponibilizacion de materiales a Developers inscritos.

### Gestion de cuestionarios y evaluaciones

- Creacion de cuestionarios asociados al contenido de capacitacion.
- Definicion de numero maximo de intentos por cuestionario.
- Registro de intentos realizados por Developers.
- Calculo de calificacion considerada como la mayor obtenida entre los intentos.

### Inscripcion y autoinscripcion

- Inscripcion de Developers en cursos por parte de Administradores y Engineer Managers.
- Autoinscripcion de Developers en cursos disponibles.
- Prevencion de inscripcion como estudiante para Administradores o Engineer Managers asociados a un curso.

### Seguimiento de progreso

- Registro del avance del Developer dentro de un curso.
- Consulta del progreso por Developer.
- Consulta agregada de progreso por curso.

### Calificaciones

- Registro de calificaciones por intento de cuestionario.
- Determinacion de la calificacion considerada usando el mayor resultado entre intentos.
- Consulta de calificaciones por Developer y por curso.

### Metricas

- Metricas por Developer.
- Metricas por curso.
- Indicadores de inscripcion, progreso, calificaciones e intentos.

## 10. Reglas de negocio

RB-01. Administradores y Engineer Managers pueden crear cursos.

RB-02. Cada curso tiene exactamente un propietario.

RB-03. Un curso puede tener varios Administradores o Engineer Managers asociados como editores.

RB-04. Los editores asociados pueden modificar el contenido del curso.

RB-05. Los editores asociados pueden modificar los modulos del curso.

RB-06. Los editores asociados pueden modificar los materiales del curso.

RB-07. Administradores y Engineer Managers pueden inscribir Developers en cursos.

RB-08. Un Developer puede autoinscribirse en cualquier curso disponible.

RB-09. Un Administrador asociado a un curso no puede inscribirse como estudiante en ese mismo curso.

RB-10. Un Engineer Manager asociado a un curso no puede inscribirse como estudiante en ese mismo curso.

RB-11. Cada cuestionario puede definir un numero maximo de intentos.

RB-12. Un Developer puede realizar un cuestionario hasta alcanzar el numero maximo de intentos definido.

RB-13. La calificacion considerada de un cuestionario para un Developer sera la mayor obtenida entre sus intentos.

RB-14. Las metricas por Developer deben considerar progreso, calificaciones e intentos por cuestionario.

RB-15. Las metricas por curso deben considerar total de inscritos, progreso y calificaciones.

## 11. Casos de uso principales

### CU-01. Autenticarse en la plataforma

Actor principal: Administrador, Engineer Manager o Developer.

Descripcion: El usuario accede al sistema mediante Logto y, tras autenticarse correctamente, ingresa a la plataforma con los permisos correspondientes a su rol.

Resultado esperado: Usuario autenticado y autorizado segun rol.

### CU-02. Crear curso

Actor principal: Administrador o Engineer Manager.

Descripcion: El actor crea un curso y queda definido un propietario unico.

Resultado esperado: Curso creado con propietario asignado.

### CU-03. Asociar editores a un curso

Actor principal: Administrador, Engineer Manager propietario o actor autorizado pendiente de definicion.

Descripcion: Se asocian Administradores o Engineer Managers como editores del curso.

Resultado esperado: Curso con editores asociados capaces de modificar contenido, modulos y materiales.

### CU-04. Gestionar contenido del curso

Actor principal: Propietario o editor asociado.

Descripcion: El actor crea o modifica modulos, materiales y cuestionarios del curso.

Resultado esperado: Curso actualizado con contenido gestionado por un actor autorizado.

### CU-05. Inscribir Developer en curso

Actor principal: Administrador o Engineer Manager.

Descripcion: El actor inscribe a un Developer en un curso.

Resultado esperado: Developer inscrito en el curso, siempre que no exista una regla que lo impida.

### CU-06. Autoinscribirse en curso

Actor principal: Developer.

Descripcion: El Developer consulta cursos disponibles y se autoinscribe en uno de ellos.

Resultado esperado: Developer inscrito en el curso disponible seleccionado.

### CU-07. Consumir materiales de curso

Actor principal: Developer inscrito.

Descripcion: El Developer accede a los modulos y materiales de un curso en el que esta inscrito.

Resultado esperado: El Developer puede avanzar en el contenido del curso y generar progreso.

### CU-08. Realizar cuestionario

Actor principal: Developer inscrito.

Descripcion: El Developer realiza un cuestionario asociado al curso, siempre que no haya alcanzado el maximo de intentos.

Resultado esperado: Intento registrado con calificacion obtenida.

### CU-09. Consultar progreso y calificaciones propias

Actor principal: Developer.

Descripcion: El Developer consulta su progreso, calificaciones e intentos asociados a sus cursos.

Resultado esperado: Informacion individual disponible para el Developer.

### CU-10. Consultar metricas por Developer

Actor principal: Administrador o Engineer Manager, alcance pendiente.

Descripcion: El actor consulta indicadores de progreso, calificaciones e intentos de un Developer.

Resultado esperado: Metricas individuales visibles segun permisos definidos.

### CU-11. Consultar metricas por curso

Actor principal: Administrador o Engineer Manager, alcance pendiente.

Descripcion: El actor consulta total de inscritos, progreso y calificaciones de un curso.

Resultado esperado: Metricas agregadas del curso visibles segun permisos definidos.

## 12. Flujos principales del sistema

### Flujo 1. Acceso al sistema

1. El usuario accede a la plataforma.
2. El sistema redirige o inicia autenticacion mediante Logto.
3. El usuario completa el proceso de login.
4. Logto confirma la identidad del usuario.
5. El sistema identifica el rol del usuario.
6. El sistema habilita las funcionalidades correspondientes.

### Flujo 2. Creacion y configuracion inicial de curso

1. Un Administrador o Engineer Manager inicia la creacion de un curso.
2. El sistema registra el curso con un propietario unico.
3. El propietario agrega o configura informacion general del curso.
4. El propietario puede asociar editores Administradores o Engineer Managers.
5. Los actores autorizados agregan modulos, materiales y cuestionarios.
6. El curso queda disponible o no disponible segun la regla de publicacion que se defina posteriormente.

### Flujo 3. Inscripcion manual de Developer

1. Un Administrador o Engineer Manager selecciona un curso.
2. Selecciona uno o varios Developers a inscribir.
3. El sistema valida que los usuarios seleccionados sean Developers.
4. El sistema registra la inscripcion.
5. El Developer queda habilitado para acceder al contenido del curso.

### Flujo 4. Autoinscripcion de Developer

1. El Developer consulta cursos disponibles.
2. Selecciona un curso.
3. El sistema valida que el curso este disponible para autoinscripcion.
4. El sistema registra la inscripcion.
5. El Developer queda habilitado para acceder al contenido.

### Flujo 5. Realizacion de cuestionario

1. El Developer accede a un cuestionario del curso.
2. El sistema valida la inscripcion del Developer.
3. El sistema valida el numero de intentos realizados.
4. Si no se alcanzo el maximo de intentos, el Developer realiza el cuestionario.
5. El sistema registra el intento y la calificacion.
6. El sistema actualiza o expone como calificacion considerada la mayor calificacion obtenida entre intentos.

### Flujo 6. Seguimiento y metricas

1. El sistema registra progreso, intentos y calificaciones.
2. El Developer puede consultar su informacion individual, si asi se confirma.
3. Administradores y Engineer Managers consultan metricas segun alcance definido.
4. El sistema presenta indicadores por Developer o por curso.

## 13. Requisitos funcionales

RF-01. El sistema debe permitir autenticacion mediante Logto.

RF-02. El sistema debe identificar el rol del usuario autenticado.

RF-03. El sistema debe permitir a Administradores crear cursos.

RF-04. El sistema debe permitir a Engineer Managers crear cursos.

RF-05. El sistema debe garantizar que cada curso tenga exactamente un propietario.

RF-06. El sistema debe permitir asociar varios Administradores o Engineer Managers como editores de un curso.

RF-07. El sistema debe permitir que editores asociados modifiquen el contenido del curso.

RF-08. El sistema debe permitir gestionar modulos de un curso.

RF-09. El sistema debe permitir gestionar materiales de aprendizaje.

RF-10. El sistema debe permitir gestionar cuestionarios o evaluaciones.

RF-11. El sistema debe permitir definir un numero maximo de intentos por cuestionario.

RF-12. El sistema debe permitir a Administradores inscribir Developers en cursos.

RF-13. El sistema debe permitir a Engineer Managers inscribir Developers en cursos.

RF-14. El sistema debe permitir que Developers se autoinscriban en cursos disponibles.

RF-15. El sistema debe impedir que un Administrador asociado a un curso se inscriba como estudiante en ese mismo curso.

RF-16. El sistema debe impedir que un Engineer Manager asociado a un curso se inscriba como estudiante en ese mismo curso.

RF-17. El sistema debe registrar intentos de cuestionarios realizados por Developers.

RF-18. El sistema debe impedir que un Developer realice mas intentos que el maximo definido para el cuestionario.

RF-19. El sistema debe registrar la calificacion obtenida en cada intento.

RF-20. El sistema debe considerar como calificacion valida la mayor calificacion obtenida entre los intentos de un Developer en un cuestionario.

RF-21. El sistema debe registrar o calcular el progreso de un Developer en un curso.

RF-22. El sistema debe permitir consultar metricas por Developer.

RF-23. El sistema debe permitir consultar metricas por curso.

RF-24. El sistema debe mostrar total de inscritos por curso.

RF-25. El sistema debe mostrar progreso por Developer.

RF-26. El sistema debe mostrar calificaciones por Developer.

RF-27. El sistema debe mostrar intentos por cuestionario para un Developer.

RF-28. El sistema debe mostrar progreso agregado por curso.

RF-29. El sistema debe mostrar calificaciones agregadas o asociadas a un curso.

## 14. Requisitos no funcionales

RNF-01. El backend debe desarrollarse en Go.

RNF-02. El backend debe seguir arquitectura hexagonal.

RNF-03. El frontend debe desarrollarse con React.

RNF-04. El frontend debe utilizar Vite.

RNF-05. El frontend debe utilizar TypeScript.

RNF-06. La base de datos debe ser PostgreSQL.

RNF-07. La autenticacion debe integrarse con Logto.

RNF-08. El sistema debe aplicar control de acceso basado en roles y relacion del usuario con el curso.

RNF-09. El sistema debe proteger informacion de progreso, calificaciones e intentos contra accesos no autorizados.

RNF-10. El sistema debe mantener separacion clara entre reglas de dominio, aplicacion, infraestructura e interfaces, de acuerdo con la arquitectura hexagonal.

RNF-11. El sistema debe permitir trazabilidad de acciones relevantes relacionadas con cursos, inscripciones, intentos y calificaciones, sujeto a definicion posterior del nivel de auditoria requerido.

RNF-12. El sistema debe ser mantenible y extensible para incorporar nuevas funcionalidades de capacitacion en etapas futuras.

RNF-13. El sistema debe ofrecer una experiencia de usuario clara para roles administrativos y de aprendizaje.

RNF-14. El sistema debe manejar errores de permisos, autenticacion y reglas de negocio de forma comprensible para el usuario.

RNF-15. El sistema debe considerar mecanismos de validacion para preservar la consistencia de reglas como propietario unico, maximo de intentos y restricciones de inscripcion.

## 15. Metricas

### Metricas por Developer

- Progreso en cursos inscritos.
- Calificaciones obtenidas.
- Intentos por cuestionario.
- Mejor calificacion por cuestionario.

### Metricas por curso

- Total de inscritos.
- Progreso de los Developers inscritos.
- Calificaciones asociadas al curso.
- Distribucion o resumen de calificaciones, sujeto a definicion posterior.

### Ambiguedades de metricas

Las siguientes definiciones deben precisarse antes del diseno detallado:

- Como se calcula exactamente el progreso de un curso.
- Si el progreso depende de materiales vistos, modulos completados, cuestionarios aprobados u otra condicion.
- Si las calificaciones por curso se agregan como promedio, nota final, mejor nota, ultima nota u otro criterio.
- Si las metricas por curso se muestran individualizadas por Developer, agregadas o ambas.

## 16. Modelo conceptual del dominio

El modelo conceptual identifica entidades, relaciones y conceptos del dominio sin definir tablas, columnas ni estructuras fisicas.

### Usuario

Representa una persona autenticada mediante Logto que utiliza el sistema. Tiene un rol dentro de la plataforma.

Relaciones conceptuales:

- Puede ser Administrador, Engineer Manager o Developer.
- Puede crear cursos si su rol lo permite.
- Puede ser propietario de cursos si su rol lo permite.
- Puede ser editor asociado de cursos si su rol lo permite.
- Puede estar inscrito en cursos si actua como Developer.
- Puede realizar intentos de cuestionarios si esta inscrito y cumple las reglas aplicables.

### Rol

Representa el nivel funcional de acceso dentro del sistema.

Roles conocidos:

- Administrador.
- Engineer Manager.
- Developer.

### Curso

Representa una unidad de capacitacion o induccion.

Relaciones conceptuales:

- Tiene exactamente un propietario.
- Puede tener varios editores asociados.
- Puede contener modulos.
- Puede contener o relacionarse con materiales.
- Puede contener o relacionarse con cuestionarios.
- Puede tener Developers inscritos.
- Genera metricas de progreso y calificaciones.

### Propietario de curso

Representa el usuario responsable principal de un curso. Cada curso debe tener uno y solo uno.

### Editor de curso

Representa un Administrador o Engineer Manager asociado al curso con permisos para modificar contenido, modulos y materiales.

### Modulo

Representa una seccion o unidad interna de un curso.

Relaciones conceptuales:

- Pertenece a un curso.
- Puede agrupar materiales.
- Puede estar relacionado con el progreso del Developer, sujeto a definicion posterior.

### Material

Representa contenido de aprendizaje utilizado dentro de un curso o modulo.

Relaciones conceptuales:

- Puede estar asociado a un curso o modulo, segun decision posterior.
- Puede contribuir al progreso, sujeto a definicion posterior.

### Cuestionario o evaluacion

Representa una actividad evaluativa asociada al aprendizaje.

Relaciones conceptuales:

- Puede pertenecer a un curso o modulo, segun decision posterior.
- Define un numero maximo de intentos.
- Recibe intentos de Developers.
- Produce calificaciones.

### Inscripcion

Representa la relacion entre un Developer y un curso.

Relaciones conceptuales:

- Vincula un Developer con un curso.
- Puede originarse por inscripcion manual o autoinscripcion.
- Habilita acceso al contenido del curso.
- Permite seguimiento de progreso y evaluaciones.

### Intento de cuestionario

Representa una ejecucion de un cuestionario por parte de un Developer.

Relaciones conceptuales:

- Pertenece a un Developer.
- Pertenece a un cuestionario.
- Registra una calificacion obtenida.
- Cuenta para el maximo de intentos permitido.

### Calificacion

Representa el resultado obtenido en una evaluacion.

Relaciones conceptuales:

- Puede estar asociada a un intento.
- La calificacion considerada para un cuestionario es la mayor entre los intentos del Developer.

### Progreso

Representa el avance del Developer dentro de un curso.

Relaciones conceptuales:

- Se asocia a un Developer inscrito y a un curso.
- Puede derivarse de materiales, modulos, cuestionarios u otros hitos, segun decision pendiente.

### Metrica

Representa informacion calculada o agregada para analisis de aprendizaje.

Relaciones conceptuales:

- Puede generarse por Developer.
- Puede generarse por curso.
- Puede incluir progreso, calificaciones, intentos y total de inscritos.

## 17. Restricciones tecnicas conocidas

- Backend en Go.
- Arquitectura hexagonal para backend.
- Frontend en React.
- Uso de Vite para tooling frontend.
- Uso de TypeScript en frontend.
- Persistencia en PostgreSQL.
- Autenticacion mediante Logto.
- El diseno tecnico posterior debe respetar separacion entre dominio, casos de uso, adaptadores e infraestructura.
- No se deben definir en esta etapa endpoints, tablas ni estructuras concretas de carpetas.

## 18. Criterios de aceptacion generales

- El documento de definicion del proyecto identifica claramente alcance, fuera de alcance, actores, permisos, reglas y funcionalidades.
- Las reglas de negocio conocidas estan documentadas sin introducir reglas no confirmadas.
- Las ambiguedades estan registradas como decisiones pendientes.
- Los requisitos funcionales estan identificados con codigos RF-XX.
- Los requisitos no funcionales estan identificados con codigos RNF-XX.
- El modelo conceptual describe los conceptos del dominio sin transformarlos en tablas de base de datos.
- La definicion del MVP esta alineada con las funcionalidades esenciales indicadas.
- El documento puede ser utilizado como base para analisis tecnico, arquitectura detallada, planificacion de desarrollo y pruebas.

## 19. Supuestos

S-01. Los usuarios ya existen o podran ser reconocidos mediante Logto, pero la fuente exacta de roles dentro del sistema debe definirse.

S-02. El rol Developer representa al usuario estudiante principal de la plataforma.

S-03. Los cursos disponibles son aquellos habilitados para inscripcion o autoinscripcion, pero el mecanismo exacto de disponibilidad esta pendiente.

S-04. Las metricas se calcularan a partir de inscripciones, progreso, intentos y calificaciones registrados en la plataforma.

S-05. El sistema sera de uso interno de la empresa.

S-06. La plataforma sera web, no movil nativa, en su primera etapa.

S-07. La arquitectura hexagonal aplicara principalmente al backend.

## 20. Riesgos

R-01. Ambiguedad en permisos entre Administrador y Engineer Manager puede generar inconsistencias funcionales.

R-02. Falta de definicion del calculo de progreso puede retrasar el diseno del dominio y de metricas.

R-03. Falta de definicion del modelo de calificacion por curso puede afectar reportes y criterios de completitud.

R-04. Dependencia de Logto para autenticacion y gestion de identidad puede requerir decisiones tempranas sobre roles, claims y sincronizacion de usuarios.

R-05. Si no se define claramente que significa "curso disponible", la autoinscripcion puede quedar abierta a interpretaciones distintas.

R-06. El manejo de permisos basado en rol y relacion con el curso puede volverse complejo si no se formaliza antes del desarrollo.

R-07. La ausencia de criterios de completitud de curso puede dificultar medir avance, aprobacion o finalizacion.

R-08. Si los cuestionarios requieren tipos de preguntas, bancos de preguntas o reglas de aprobacion avanzadas, el alcance del MVP podria crecer.

## 21. Decisiones pendientes

DP-01. Definir si Engineer Manager tiene los mismos permisos globales que Administrador o solo sobre cursos propios/asociados.

Alternativas:

- A. Engineer Manager puede operar sobre cualquier curso, igual que Administrador.
- B. Engineer Manager solo puede operar sobre cursos donde es propietario o editor.
- C. Engineer Manager puede crear cursos e inscribir Developers, pero con restricciones por equipo o area.

DP-02. Definir quien puede asociar o remover editores de un curso.

Alternativas:

- A. Solo el propietario del curso.
- B. Propietario y Administradores.
- C. Propietario, Administradores y editores existentes.

DP-03. Definir si un Administrador o Engineer Manager puede inscribirse como estudiante en cursos donde no es propietario ni editor.

Alternativas:

- A. Si, siempre que no este asociado al curso.
- B. No, solo Developers pueden inscribirse como estudiantes.

DP-04. Definir que significa que un curso este "disponible".

Alternativas:

- A. Curso publicado manualmente.
- B. Curso activo por defecto desde su creacion.
- C. Curso disponible solo si cumple condiciones minimas de contenido.

DP-05. Definir como se calcula el progreso del Developer.

Alternativas:

- A. Por porcentaje de materiales completados.
- B. Por porcentaje de modulos completados.
- C. Por combinacion de materiales y cuestionarios.
- D. Por reglas configurables por curso.

DP-06. Definir que significa completar un curso.

Alternativas:

- A. Completar todos los materiales.
- B. Completar todos los modulos.
- C. Aprobar todos los cuestionarios requeridos.
- D. Combinacion de contenido revisado y evaluaciones.

DP-07. Definir si existira nota minima de aprobacion por cuestionario o curso.

Alternativas:

- A. Si, por cuestionario.
- B. Si, por curso.
- C. No en el MVP.

DP-08. Definir tipos de preguntas soportadas en cuestionarios.

Alternativas:

- A. Opcion multiple simple.
- B. Opcion multiple multiple.
- C. Verdadero/falso.
- D. Respuesta abierta.
- E. Otro conjunto a definir.

DP-09. Definir si los cuestionarios pertenecen directamente al curso, a modulos o a ambos.

Alternativas:

- A. Cuestionarios por curso.
- B. Cuestionarios por modulo.
- C. Ambos niveles.

DP-10. Definir si los materiales pertenecen directamente al curso, a modulos o a ambos.

Alternativas:

- A. Materiales por curso.
- B. Materiales por modulo.
- C. Ambos niveles.

DP-11. Definir si las metricas por curso seran agregadas, individualizadas o ambas.

Alternativas:

- A. Solo agregadas.
- B. Agregadas e individualizadas por Developer.

DP-12. Definir visibilidad de metricas para Developers.

Alternativas:

- A. Developer solo ve sus propias metricas.
- B. Developer ve sus metricas y comparativos anonimizados.
- C. Developer no ve metricas, solo progreso y calificaciones propias.

DP-13. Definir si se requiere auditoria formal de cambios.

Alternativas:

- A. Auditoria basica de eventos principales.
- B. Auditoria detallada de cambios de contenido, inscripciones y evaluaciones.
- C. Sin auditoria en MVP.

DP-14. Definir si existiran estados de curso.

Alternativas:

- A. Borrador, publicado, archivado.
- B. Activo, inactivo.
- C. Sin estados en MVP.

DP-15. Definir si las inscripciones manuales requieren notificacion al Developer.

Alternativas:

- A. Si, mediante mecanismo a definir.
- B. No en el MVP.

DP-16. Definir si los materiales seran archivos subidos, enlaces externos, texto interno u otros formatos.

Alternativas:

- A. Enlaces externos.
- B. Archivos subidos.
- C. Texto o contenido interno.
- D. Combinacion de formatos.

## 22. Definicion propuesta del MVP

El MVP debe enfocarse en validar el flujo esencial de capacitacion interna: crear cursos, organizar contenido, inscribir Developers, permitir autoinscripcion, realizar cuestionarios con intentos limitados y consultar progreso, calificaciones y metricas basicas.

### Incluido en el MVP

- Autenticacion mediante Logto.
- Reconocimiento de roles: Administrador, Engineer Manager y Developer.
- Creacion de cursos por Administradores y Engineer Managers.
- Propietario unico por curso.
- Asociacion de editores Administradores o Engineer Managers.
- Gestion basica de modulos.
- Gestion basica de materiales.
- Gestion basica de cuestionarios.
- Definicion de maximo de intentos por cuestionario.
- Inscripcion manual de Developers por Administradores y Engineer Managers.
- Autoinscripcion de Developers en cursos disponibles.
- Restriccion de inscripcion como estudiante para Administradores o Engineer Managers asociados al curso.
- Registro de intentos de cuestionario.
- Calculo de mejor calificacion por cuestionario.
- Seguimiento basico de progreso.
- Consulta de metricas por Developer: progreso, calificaciones e intentos por cuestionario.
- Consulta de metricas por curso: total de inscritos, progreso y calificaciones.

### Excluido del MVP

- Certificados.
- Gamificacion.
- Notificaciones.
- Analitica avanzada.
- Integraciones externas adicionales.
- Aplicacion movil nativa.
- Flujos avanzados de aprobacion.
- Bancos de preguntas avanzados, salvo decision posterior.
- Reportes exportables, salvo decision posterior.
- Auditoria detallada, salvo decision posterior.

### Condiciones para cerrar definicion del MVP

Antes de pasar a diseno tecnico detallado, deben resolverse al menos las siguientes decisiones pendientes:

- Alcance exacto de permisos de Engineer Manager.
- Definicion de curso disponible.
- Ubicacion conceptual de materiales y cuestionarios.
- Calculo de progreso.
- Criterio de completitud de curso.
- Tipos de preguntas soportadas en el MVP.
- Visibilidad exacta de metricas por rol.
