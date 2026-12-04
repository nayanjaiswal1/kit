"use client";

import { createContext, useContext } from "react";
import { formatMoney } from "../lib/money";

const CurrencyContext = createContext<string>("INR");

interface CurrencyProviderProps {
  currency: string;
  children: React.ReactNode;
}

export function CurrencyProvider({ currency, children }: CurrencyProviderProps) {
  return <CurrencyContext.Provider value={currency}>{children}</CurrencyContext.Provider>;
}

export function useCurrency(): string {
  return useContext(CurrencyContext);
}

export function useMoney(): (minorUnits: number) => string {
  const currency = useCurrency();
  return (minorUnits: number) => formatMoney(minorUnits, currency);
}
