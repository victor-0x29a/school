"use client";

import { createContext, useCallback, useEffect, useRef, useState } from "react";

export interface ToastContextAttributes {
  isOpened: boolean;
  setIsOpened: (value: boolean) => void;
  addToast: (content: string, title: string) => void;
  toastData: { title: string; content: string };
}

export const ToastContext = createContext<ToastContextAttributes | undefined>(
  undefined
);

export const ToastProvider = ({ children }: { children: React.ReactNode }) => {
  const [isOpened, setIsOpened] = useState(false);
  const [toastData, setToastData] = useState({
    title: "",
    content: "",
  });
  const timerRef = useRef(0);

  const addToast = useCallback((content: string, title: string) => {
    setIsOpened(false);
    setToastData({
      content,
      title,
    });
    window.clearTimeout(timerRef.current);
    timerRef.current = window.setTimeout(() => {
      setIsOpened(true);
    }, 100);
  }, []);

  useEffect(() => {
    return () => {
      clearTimeout(timerRef.current);
    };
  }, []);

  return (
    <ToastContext.Provider
      value={{
        isOpened,
        addToast,
        toastData,
        setIsOpened,
      }}
    >
      {children}
    </ToastContext.Provider>
  );
};
