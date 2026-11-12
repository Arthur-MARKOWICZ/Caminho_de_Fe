export type Lesson = {
  id: string
  title: string
  bodyMarkdown: string
}

export async function fetchLesson(id: string): Promise<Lesson> {
  const response = await fetch(`/api/v1/lessons/${encodeURIComponent(id)}`)
  if (!response.ok) {
    throw new Error(`failed to load lesson ${id}: ${response.status}`)
  }
  return (await response.json()) as Lesson
}
