export type Material = { id: string; title: string; kind: 'Video' | 'Reading' | 'Quiz'; duration: string; complete?: boolean }
export type Course = { id: string; title: string; category: string; instructor: string; status: 'Published' | 'Draft'; progress: number; duration: string; lessons: number; description: string; accent: string; modules: { id: string; title: string; materials: Material[] }[] }

export const courses: Course[] = [
  { id: 'leadership', title: 'Leading High-Performance Teams', category: 'Leadership', instructor: 'Maya Chen', status: 'Published', progress: 68, duration: '4h 20m', lessons: 12, accent: 'from-sky-500 to-blue-700', description: 'Build the habits, rituals, and communication systems that help teams do their best work.', modules: [
    { id: 'm1', title: 'Foundations of high performance', materials: [{ id: 'a', title: 'Welcome to the course', kind: 'Video', duration: '08 min', complete: true }, { id: 'b', title: 'What high-performing teams do differently', kind: 'Reading', duration: '12 min', complete: true }] },
    { id: 'm2', title: 'Communicate with clarity', materials: [{ id: 'c', title: 'Communication styles', kind: 'Video', duration: '18 min', complete: true }, { id: 'd', title: 'The art of useful feedback', kind: 'Video', duration: '28 min' }, { id: 'e', title: 'Knowledge check', kind: 'Quiz', duration: '05 min' }] },
    { id: 'm3', title: 'Build team rituals', materials: [{ id: 'f', title: 'Designing rituals that stick', kind: 'Reading', duration: '22 min' }] },
  ] },
  { id: 'cyber', title: 'Cybersecurity Essentials', category: 'Compliance', instructor: 'Derek Willis', status: 'Published', progress: 32, duration: '2h 45m', lessons: 8, accent: 'from-teal-500 to-emerald-700', description: 'Protect company data with practical security habits for every day work.', modules: [] },
  { id: 'data', title: 'Data Storytelling with Confidence', category: 'Professional Skills', instructor: 'Aisha Patel', status: 'Published', progress: 0, duration: '3h 10m', lessons: 10, accent: 'from-indigo-500 to-violet-700', description: 'Turn complex insights into clear, memorable stories that move decisions forward.', modules: [] },
  { id: 'wellbeing', title: 'Sustainable Work & Wellbeing', category: 'Wellbeing', instructor: 'Jon Bell', status: 'Published', progress: 100, duration: '1h 40m', lessons: 6, accent: 'from-amber-500 to-orange-600', description: 'Create sustainable rhythms for focus, energy, and recovery.', modules: [] },
]

export const categories = ['All courses', 'Leadership', 'Compliance', 'Professional skills', 'Wellbeing']
