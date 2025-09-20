"use client";

import { ToastContext, ToastContextAttributes } from "@/context/toast.context";
import { useContext } from "react";

export const useToast = (): ToastContextAttributes => {
  const toastContext = useContext(ToastContext);

  return toastContext as ToastContextAttributes;
};
