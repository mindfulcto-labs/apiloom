"use client"

import { useState, useCallback } from "react"
import { Copy, Check, Download } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { SDK_LANGUAGES } from "@/lib/sdk/templates"
import { generateSDK, generateZip, downloadBlob } from "@/lib/sdk/generate"

interface SDKViewerProps {
  baseUrl: string
  apiKey: string
  apiName: string
}

export function SDKViewer({ baseUrl, apiKey, apiName }: SDKViewerProps) {
  const [copiedLang, setCopiedLang] = useState<string | null>(null)
  const [downloading, setDownloading] = useState<string | null>(null)

  const params = { baseUrl, apiKey, apiName }

  const handleCopy = useCallback(
    async (language: string) => {
      const code = generateSDK(language, params)
      await navigator.clipboard.writeText(code)
      setCopiedLang(language)
      setTimeout(() => setCopiedLang(null), 2000)
    },
    [baseUrl, apiKey, apiName]
  )

  const handleDownload = useCallback(
    async (language: string) => {
      setDownloading(language)
      try {
        const blob = await generateZip(language, params)
        const slug = apiName
          .toLowerCase()
          .replace(/[^a-z0-9]+/g, "-")
          .replace(/(^-|-$)/g, "")
        downloadBlob(blob, `${slug}-${language}-sdk.zip`)
      } finally {
        setDownloading(null)
      }
    },
    [baseUrl, apiKey, apiName]
  )

  return (
    <Tabs defaultValue="curl" className="w-full">
      <TabsList className="w-full justify-start">
        {SDK_LANGUAGES.map((lang) => (
          <TabsTrigger key={lang.id} value={lang.id}>
            {lang.displayName}
          </TabsTrigger>
        ))}
      </TabsList>

      {SDK_LANGUAGES.map((lang) => {
        const code = generateSDK(lang.id, params)
        return (
          <TabsContent key={lang.id} value={lang.id} className="mt-4">
            <div className="relative rounded-lg border border-border bg-zinc-950 overflow-hidden">
              {/* Action buttons */}
              <div className="flex items-center justify-end gap-2 px-3 py-2 border-b border-zinc-800">
                <span className="text-xs text-zinc-500 mr-auto">
                  {lang.fileName}
                </span>
                <Button
                  size="sm"
                  variant="ghost"
                  className="h-7 text-xs text-zinc-400 hover:text-zinc-200"
                  onClick={() => handleCopy(lang.id)}
                >
                  {copiedLang === lang.id ? (
                    <>
                      <Check className="size-3.5 mr-1 text-emerald-400" />
                      Copied
                    </>
                  ) : (
                    <>
                      <Copy className="size-3.5 mr-1" />
                      Copy
                    </>
                  )}
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  className="h-7 text-xs text-zinc-400 hover:text-zinc-200"
                  onClick={() => handleDownload(lang.id)}
                  disabled={downloading === lang.id}
                >
                  <Download className="size-3.5 mr-1" />
                  {downloading === lang.id ? "Zipping..." : "Download ZIP"}
                </Button>
              </div>

              {/* Code block */}
              <pre className="overflow-x-auto p-4 text-sm leading-relaxed">
                <code className="font-mono text-zinc-300 whitespace-pre">
                  {code}
                </code>
              </pre>
            </div>
          </TabsContent>
        )
      })}
    </Tabs>
  )
}
