"use client";

import { registerUser } from "@/core";
import { RegisterUserDto } from "@/core/types/auth.types";
import { AxiosResponse } from "axios";
import { useCallback, useState } from "react";

export const useAuth = () => {
  const [isLoadingRegister, setIsLoadingRegister] = useState(false);

  const register = useCallback(
    (data: RegisterUserDto): Promise<string | AxiosResponse<undefined>> => {
      if (isLoadingRegister) return Promise.reject("fetching");
      setIsLoadingRegister(true);
      return registerUser(data).finally(() => {
        setIsLoadingRegister(false);
      });
    },
    [isLoadingRegister]
  );

  return {
    register,
    isLoadingRegister,
  };
};
