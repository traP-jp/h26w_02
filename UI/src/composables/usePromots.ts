import { ref } from 'vue'
import { ApiError } from '../api/client'
import { getPrompts } from '../api/prompt'
import type { prompt } from '../types/prompt'

export function usePrompts(){
    const items = ref<prompt[]>([])
    const loading = ref(false)
    const error = ref<string| null>(null)

    async function fetchPrompts(){
        loading.value = true
        error.value = null

        try{
            items.value = await getPrompts()
        }catch(e){
            if(e instanceof ApiError){
                error.value = e.message
            }
            else {
                error.value = 'エラーの読み込みに失敗しました'
            }
        }finally {
            loading.value = false
        }
    }

    return {items,loading,error,fetchPrompts}
}