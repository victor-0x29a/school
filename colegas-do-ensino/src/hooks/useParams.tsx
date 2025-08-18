"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useMemo } from "react";

export const useParams = () => {
  const searchParams = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();

  const setParams = useCallback(
    (params: [string, string][]) => {
      const paramsToAdd = new URLSearchParams(searchParams.toString());

      params.forEach(([paramKey, paramValue]) => {
        paramsToAdd.set(paramKey, paramValue);
      });

      console.log(paramsToAdd.toString());

      router.push(`${pathname}?${paramsToAdd.toString()}`);
    },
    [pathname, router, searchParams]
  );

  const removeParam = useCallback(
    (key: string) => {
      const paramsToModify = new URLSearchParams(searchParams.toString());

      paramsToModify.delete(key);

      router.push(`${pathname}?${paramsToModify.toString()}`);
    },
    [pathname, router, searchParams]
  );

  const params = useMemo(() => {
    const paramsObj: Record<string, string> = {};

    searchParams.forEach((value, key) => {
      paramsObj[key] = value;
    });

    return paramsObj;
  }, [searchParams]);

  return {
    setParams,
    removeParam,
    params,
  };
};
