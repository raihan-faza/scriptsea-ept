import { createAuthClient } from "better-auth/react"
import type { auth } from "@/app/api/auth/auth"
import type { EnrichedSession } from "@/app/api/auth/payloads"
import { jwtClient } from "better-auth/client/plugins"

export const authClient = createAuthClient({
    baseURL: process.env.NEXT_PUBLIC_BASE_URL,
    plugins: [
        jwtClient()
    ]
}) satisfies ReturnType<typeof createAuthClient>

import { useState, useEffect } from "react"


export async function getClientSession(): Promise<EnrichedSession | null> {
    const { data } = await authClient.getSession()
    return data as EnrichedSession | null
}

export type AuthClient = typeof authClient

export function useUserId(): string {
    const { data: session } = authClient.useSession()
    const [userId, setUserId] = useState<string>(() => {
        if (typeof window !== "undefined") {
            return localStorage.getItem("last_logged_in_user_id") || ""
        }
        return ""
    })

    useEffect(() => {
        if (session?.user?.id) {
            setUserId(session.user.id)
            localStorage.setItem("last_logged_in_user_id", session.user.id)
        }
    }, [session])

    return userId
}

import { usePathname } from "next/navigation"


export function useSessionOfflineSafe() {
    const pathname = usePathname()
    const { data: session, isPending, refetch, ...rest } = authClient.useSession()


    const [cachedSession, setCachedSession] = useState<any>(() => {
        if (typeof window === "undefined") return null
        const cached = localStorage.getItem("cached_session")
        if (cached) {
            try { return JSON.parse(cached) } catch { }
        }
        if (document.cookie.includes("logged_in=true")) {
            return true
        }
        return null
    })

    useEffect(() => {
        if (typeof window !== "undefined") {
            const cached = localStorage.getItem("cached_session")
            if (cached) {
                try {
                    setCachedSession(JSON.parse(cached))
                } catch (e) {
                    console.error("Failed to parse cached session:", e)
                }
            } else if (document.cookie.includes("logged_in=true")) {
                setCachedSession(true)
            }
        }
    }, [])

    useEffect(() => {
        if (session) {
            localStorage.setItem("cached_session", JSON.stringify(session))
            setCachedSession(session)
        } else if (session === null && typeof navigator !== "undefined" && navigator.onLine) {
            localStorage.removeItem("cached_session")
            setCachedSession(null)
            if (typeof window !== "undefined") {
                document.cookie = "logged_in=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT; SameSite=Lax; Secure"
            }
        }
    }, [session])

    useEffect(() => {
        if (typeof window !== "undefined") {
            const hasLoggedInCookie = document.cookie.includes("logged_in=true")
            if (hasLoggedInCookie && !session && !isPending && navigator.onLine) {
                refetch()
            }
        }
    }, [pathname, session, isPending, refetch])

    const activeSession = session || cachedSession
    const activePending = isPending && !activeSession

    return { data: activeSession, isPending: activePending, refetch, ...rest }
}

