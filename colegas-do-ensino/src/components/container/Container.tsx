"use client";

import { ContainerProps } from "./Container.types";

export const Container = ({ children }: ContainerProps) => {
  return (
    <div className="font-inter w-[100vw] h-[100vh]">
      <div className="container mx-auto">{children}</div>
    </div>
  );
};
