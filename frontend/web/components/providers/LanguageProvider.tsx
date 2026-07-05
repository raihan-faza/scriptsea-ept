"use client";

import React, { createContext, useContext, useState, useEffect } from "react";
import { Locale, translations } from "@/lib/translations";

interface LanguageContextType {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: keyof typeof translations.en) => string;
}

const LanguageContext = createContext<LanguageContextType | undefined>(undefined);

export function LanguageProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>("en");
  const [isHydrated, setIsHydrated] = useState(false);

  useEffect(() => {
    if (typeof window !== "undefined") {
      const storedLocale = localStorage.getItem("preferred_locale") as Locale;
      if (storedLocale === "en" || storedLocale === "id") {
        setLocaleState(storedLocale);
      } else {
        // Fallback to browser language if available
        const browserLang = navigator.language.split("-")[0];
        if (browserLang === "id") {
          setLocaleState("id");
        }
      }
      setIsHydrated(true);
    }
  }, []);

  const setLocale = (newLocale: Locale) => {
    setLocaleState(newLocale);
    if (typeof window !== "undefined") {
      localStorage.setItem("preferred_locale", newLocale);
    }
  };

  const t = (key: keyof typeof translations.en): string => {
    // If not hydrated yet, default to English to prevent SSR hydration mismatch
    const activeLocale = isHydrated ? locale : "en";
    return translations[activeLocale]?.[key] || translations.en[key] || String(key);
  };

  return (
    <LanguageContext.Provider value={{ locale, setLocale, t }}>
      {children}
    </LanguageContext.Provider>
  );
}

export function useLanguage() {
  const context = useContext(LanguageContext);
  if (!context) {
    throw new Error("useLanguage must be used within a LanguageProvider");
  }
  return context;
}
