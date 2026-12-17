import type { message } from "./message";

export type prompt = {
  id: string;
  message: message;
}

export type promptResponse = {
    items: prompt[];
    nextCursor: string | null;
}

export type createPostRequest = {
    body?:string;
    image?:File;
    anonymous?:boolean;
}
