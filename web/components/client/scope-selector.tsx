"use client"

import { useCallback } from "react"
import { Checkbox } from "@/components/ui/checkbox"
import { Label } from "@/components/ui/label"
import { Button } from "@/components/ui/button"
import type { PublishedAPI } from "@/lib/api/types"

interface ScopeSelectorProps {
  apis: PublishedAPI[]
  value: string[]
  onChange: (scopes: string[]) => void
}

export function ScopeSelector({ apis, value, onChange }: ScopeSelectorProps) {
  const hasScope = useCallback(
    (scope: string) => value.includes(scope),
    [value]
  )

  function toggleScope(scope: string) {
    if (hasScope(scope)) {
      onChange(value.filter((s) => s !== scope))
    } else {
      onChange([...value, scope])
    }
  }

  function selectAll() {
    const allScopes: string[] = []
    for (const api of apis) {
      allScopes.push(`api:${api.id}:read`, `api:${api.id}:write`)
    }
    onChange(allScopes)
  }

  function clearAll() {
    onChange([])
  }

  return (
    <div className="space-y-3">
      <div className="flex items-center justify-between">
        <p className="text-xs font-medium text-muted-foreground">
          API Permissions
        </p>
        <div className="flex gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-6 text-xs px-2"
            onClick={selectAll}
          >
            Select All
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-6 text-xs px-2"
            onClick={clearAll}
          >
            Clear All
          </Button>
        </div>
      </div>

      <div className="max-h-48 overflow-y-auto rounded-md border border-border p-2 space-y-2">
        {apis.map((api) => {
          const readScope = `api:${api.id}:read`
          const writeScope = `api:${api.id}:write`

          return (
            <div key={api.id} className="flex items-center gap-4 py-1">
              <span className="text-sm text-foreground min-w-[140px] truncate">
                {api.name}
              </span>
              <div className="flex items-center gap-4">
                <div className="flex items-center gap-1.5">
                  <Checkbox
                    id={readScope}
                    checked={hasScope(readScope)}
                    onCheckedChange={() => toggleScope(readScope)}
                  />
                  <Label htmlFor={readScope} className="text-xs cursor-pointer">
                    Read
                  </Label>
                </div>
                <div className="flex items-center gap-1.5">
                  <Checkbox
                    id={writeScope}
                    checked={hasScope(writeScope)}
                    onCheckedChange={() => toggleScope(writeScope)}
                  />
                  <Label htmlFor={writeScope} className="text-xs cursor-pointer">
                    Write
                  </Label>
                </div>
              </div>
            </div>
          )
        })}
      </div>

      {value.length === 0 && (
        <p className="text-xs text-muted-foreground italic">
          No restrictions -- key will have full access
        </p>
      )}
      {value.length > 0 && (
        <p className="text-xs text-muted-foreground">
          {value.length} scope{value.length !== 1 ? "s" : ""} selected
        </p>
      )}
    </div>
  )
}
