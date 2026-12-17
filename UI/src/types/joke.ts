import type { message } from "./message";
import type { prompt } from "./prompt";

export type joke = {
    id:string;
    prompt:prompt;
    message:message;
    wStampCount:number;
    totalStampCount:number;
}

export type jokeResponse = {
    items: joke[];
    nextCursor: string | null;
}

export type createJokeRequest = {
    body:string;
    anonymous?:boolean;
}