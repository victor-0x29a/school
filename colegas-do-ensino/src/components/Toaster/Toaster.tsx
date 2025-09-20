"use client";

import { useToast } from "@/hooks/useToast";
import { Toast } from "radix-ui";

import "./Toaster.css";

export const Toaster = () => {
  const { isOpened, setIsOpened, toastData } = useToast();
  return (
    <>
      <Toast.Root
        className="ToastRoot"
        open={isOpened}
        onOpenChange={setIsOpened}
      >
        <Toast.Title className="ToastTitle">{toastData.title}</Toast.Title>
        <Toast.Description asChild>{toastData.content}</Toast.Description>
        {/* TO DO: toast action */}
        {/* <Toast.Action
          className="ToastAction"
          asChild
          altText="Goto schedule to undo"
        >
          <button className="Button small green">Undo</button>
        </Toast.Action> */}
      </Toast.Root>
      <Toast.Viewport className="ToastViewport" />
    </>
  );
};
