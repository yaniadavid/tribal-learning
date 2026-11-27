INSERT INTO courses (id, title, description, owner_id, available_for_enrollment, created_at, updated_at)
VALUES
  ('11111111-1111-1111-1111-111111111111', 'Onboarding tecnico Tribal', 'Ruta inicial para conocer las herramientas, practicas y acuerdos de trabajo del equipo.', 'dev-user', true, now(), now()),
  ('22222222-2222-2222-2222-222222222222', 'Buenas practicas de entrega', 'Curso practico para planificar, revisar y entregar cambios con calidad.', 'dev-user', true, now(), now()),
  ('33333333-3333-3333-3333-333333333333', 'Seguridad basica para developers', 'Fundamentos de seguridad aplicada al desarrollo diario.', 'dev-user', false, now(), now())
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  owner_id = EXCLUDED.owner_id,
  available_for_enrollment = EXCLUDED.available_for_enrollment,
  updated_at = now();

INSERT INTO course_editors (course_id, user_id, role)
VALUES
  ('11111111-1111-1111-1111-111111111111', 'dev-user', 'administrator'),
  ('22222222-2222-2222-2222-222222222222', 'dev-user', 'engineer_manager'),
  ('33333333-3333-3333-3333-333333333333', 'dev-user', 'administrator')
ON CONFLICT (course_id, user_id) DO UPDATE SET role = EXCLUDED.role;

INSERT INTO course_modules (id, course_id, title, position)
VALUES
  ('11111111-1111-1111-1111-000000000001', '11111111-1111-1111-1111-111111111111', 'Conoce el ecosistema', 0),
  ('11111111-1111-1111-1111-000000000002', '11111111-1111-1111-1111-111111111111', 'Flujo de trabajo diario', 1),
  ('22222222-2222-2222-2222-000000000001', '22222222-2222-2222-2222-222222222222', 'Planeacion y alcance', 0),
  ('22222222-2222-2222-2222-000000000002', '22222222-2222-2222-2222-222222222222', 'Revision y cierre', 1),
  ('33333333-3333-3333-3333-000000000001', '33333333-3333-3333-3333-333333333333', 'Riesgos comunes', 0)
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  position = EXCLUDED.position;

INSERT INTO course_materials (id, module_id, title, kind, url, position)
VALUES
  ('11111111-1111-1111-1111-100000000001', '11111111-1111-1111-1111-000000000001', 'Mapa de herramientas internas', 'Reading', 'https://intranet.local/tools', 0),
  ('11111111-1111-1111-1111-100000000002', '11111111-1111-1111-1111-000000000001', 'Como pedir acceso a sistemas', 'Guide', 'https://intranet.local/access', 1),
  ('11111111-1111-1111-1111-100000000003', '11111111-1111-1111-1111-000000000002', 'Rituales del equipo', 'Video', 'https://intranet.local/rituals', 0),
  ('11111111-1111-1111-1111-100000000004', '11111111-1111-1111-1111-000000000002', 'Checklist de primera entrega', 'Checklist', 'https://intranet.local/first-delivery', 1),
  ('22222222-2222-2222-2222-100000000001', '22222222-2222-2222-2222-000000000001', 'Historias claras y criterios de aceptacion', 'Reading', 'https://intranet.local/stories', 0),
  ('22222222-2222-2222-2222-100000000002', '22222222-2222-2222-2222-000000000001', 'Dividir entregas pequenas', 'Guide', 'https://intranet.local/slicing', 1),
  ('22222222-2222-2222-2222-100000000003', '22222222-2222-2222-2222-000000000002', 'Pull requests faciles de revisar', 'Reading', 'https://intranet.local/pull-requests', 0),
  ('33333333-3333-3333-3333-100000000001', '33333333-3333-3333-3333-000000000001', 'Manejo de secretos en desarrollo', 'Reading', 'https://intranet.local/secrets', 0)
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title,
  kind = EXCLUDED.kind,
  url = EXCLUDED.url,
  position = EXCLUDED.position;

INSERT INTO course_enrollments (course_id, developer_id, source)
VALUES
  ('11111111-1111-1111-1111-111111111111', 'dev-user', 'self')
ON CONFLICT (course_id, developer_id) DO UPDATE SET source = EXCLUDED.source;

INSERT INTO quizzes (id, course_id, module_id, name, description, max_attempts)
VALUES
  ('11111111-1111-1111-1111-200000000001', '11111111-1111-1111-1111-111111111111', '11111111-1111-1111-1111-000000000002', 'Validacion de onboarding', 'Comprueba que conoces el flujo inicial del equipo.', 3),
  ('22222222-2222-2222-2222-200000000001', '22222222-2222-2222-2222-222222222222', '22222222-2222-2222-2222-000000000002', 'Buenas practicas de entrega', 'Evaluacion corta sobre entregas y revision de cambios.', 2)
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name,
  description = EXCLUDED.description,
  max_attempts = EXCLUDED.max_attempts,
  updated_at = now();

INSERT INTO quiz_questions (id, quiz_id, text, position, points)
VALUES
  ('11111111-1111-1111-1111-300000000001', '11111111-1111-1111-1111-200000000001', 'Que deberias revisar antes de pedir acceso a una herramienta interna?', 0, 1),
  ('11111111-1111-1111-1111-300000000002', '11111111-1111-1111-1111-200000000001', 'Cual es una buena practica para la primera entrega?', 1, 1),
  ('22222222-2222-2222-2222-300000000001', '22222222-2222-2222-2222-200000000001', 'Que hace mas facil revisar un pull request?', 0, 1)
ON CONFLICT (id) DO UPDATE SET
  text = EXCLUDED.text,
  position = EXCLUDED.position,
  points = EXCLUDED.points;

INSERT INTO answer_options (id, question_id, text, position, is_correct)
VALUES
  ('11111111-1111-1111-1111-400000000001', '11111111-1111-1111-1111-300000000001', 'La guia de accesos y el motivo del permiso', 0, true),
  ('11111111-1111-1111-1111-400000000002', '11111111-1111-1111-1111-300000000001', 'Solicitar todos los accesos disponibles', 1, false),
  ('11111111-1111-1111-1111-400000000003', '11111111-1111-1111-1111-300000000002', 'Entregar un cambio pequeno y verificable', 0, true),
  ('11111111-1111-1111-1111-400000000004', '11111111-1111-1111-1111-300000000002', 'Acumular varios cambios sin revision', 1, false),
  ('22222222-2222-2222-2222-400000000001', '22222222-2222-2222-2222-300000000001', 'Un alcance pequeno con contexto y pruebas claras', 0, true),
  ('22222222-2222-2222-2222-400000000002', '22222222-2222-2222-2222-300000000001', 'Un cambio grande sin descripcion', 1, false)
ON CONFLICT (id) DO UPDATE SET
  text = EXCLUDED.text,
  position = EXCLUDED.position,
  is_correct = EXCLUDED.is_correct;
