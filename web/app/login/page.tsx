"use client"

import { Suspense, useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Badge } from "@/components/ui/badge"
import { MOCK_USERS } from "@/lib/auth/mock-provider"
import { useAuthStore } from "@/lib/stores/auth-store"

function LoginForm() {
  const [selectedEmail, setSelectedEmail] = useState<string>("")
  const router = useRouter()
  const searchParams = useSearchParams()
  const login = useAuthStore((s) => s.login)

  const from = searchParams.get("from")

  function handleLogin() {
    if (!selectedEmail) return
    login(selectedEmail)
    // Redirect client users to /catalog by default, others to /dashboard
    const user = MOCK_USERS.find((u) => u.email === selectedEmail)
    const defaultPath = user?.role === "client" ? "/catalog" : "/dashboard"
    router.push(from || defaultPath)
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-background">
      <Card className="w-full max-w-sm">
        <CardHeader className="text-center">
          <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-lg bg-primary text-primary-foreground font-bold text-lg">
            FG
          </div>
          <CardTitle className="text-xl">FlexGateway Portal</CardTitle>
          <CardDescription>
            Development login -- select a mock user
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4">
            <Select
              value={selectedEmail}
              onValueChange={(v) => setSelectedEmail(v ?? "")}
            >
              <SelectTrigger>
                <SelectValue placeholder="Select a user..." />
              </SelectTrigger>
              <SelectContent>
                {MOCK_USERS.map((user) => (
                  <SelectItem key={user.email} value={user.email}>
                    <span className="flex items-center gap-2">
                      {user.name}
                      <Badge variant="outline" className="text-xs">
                        {user.role}
                      </Badge>
                    </span>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>

            <Button
              onClick={handleLogin}
              disabled={!selectedEmail}
              className="w-full"
            >
              Sign in
            </Button>

            <p className="text-center text-xs text-muted-foreground">
              Replace with Zitadel OIDC in production. See DS-2.3.
            </p>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

export default function LoginPage() {
  return (
    <Suspense>
      <LoginForm />
    </Suspense>
  )
}
