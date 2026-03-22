// ---------------------------------------------------------------------------
// SDK code generation + ZIP download
// ---------------------------------------------------------------------------

import JSZip from "jszip"
import { SDK_LANGUAGES, getTemplate, getReadme, type TemplateParams } from "./templates"

/** Generate SDK source code for a given language. */
export function generateSDK(language: string, params: TemplateParams): string {
  return getTemplate(language, params)
}

/** Generate a ZIP archive containing the SDK file and a README. */
export async function generateZip(
  language: string,
  params: TemplateParams
): Promise<Blob> {
  const lang = SDK_LANGUAGES.find((l) => l.id === language)
  if (!lang) throw new Error(`Unknown language: ${language}`)

  const zip = new JSZip()

  const folderName = `${slugify(params.apiName)}-${language}-sdk`
  const folder = zip.folder(folderName)
  if (!folder) throw new Error("Failed to create zip folder")

  folder.file(lang.fileName, getTemplate(language, params))
  folder.file("README.md", getReadme(language, params))

  return zip.generateAsync({ type: "blob" })
}

/** Trigger a browser download for a blob. */
export function downloadBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob)
  const a = document.createElement("a")
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

function slugify(name: string): string {
  return name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/(^-|-$)/g, "")
}
