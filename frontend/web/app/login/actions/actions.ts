"use server"

import { cookies, headers } from "next/headers"
import { auth } from "@/app/api/auth/auth"

export interface LoginState {
  error?: string
  success?: boolean
}

export async function SubmitLoginForm(prevState: LoginState | null, formData: FormData): Promise<LoginState> {
  const email = (formData.get("email") as string)?.trim()
  const password = formData.get("password") as string

  if (!email || !password) {
    return { error: "Please enter your email and password." }
  }

  try {
    await auth.api.signInEmail({
      body: { email, password },
      headers: await headers(),
    })
  } catch (error: any) {
    return { error: error.message || "Invalid credentials. Please try again." }
  }

  const cookieStore = await cookies()
  cookieStore.set("logged_in", "true", { path: "/" })

  return { success: true }
}
