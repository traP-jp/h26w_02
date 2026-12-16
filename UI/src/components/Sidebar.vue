<script setup lang="ts">
const menus =[
    {label: "post",to:"/"},
    {label: "test",to:"/hello"},
    //{label: "odai",to: "/odai"}
]
</script>

<template>
    <aside class="sidebar">
        <div>(ここにいい感じのロゴを配置)</div>
        <ul>
            <li v-for="value in menus" :key="value.to">
                <RouterLink :to="value.to">{{value.label}}</RouterLink>
            </li>
        </ul>
    </aside>
</template>

<style scoped>
.sidebar {
    width: 22%;
    height: 100dvh;
    background: #f5f5f5;
    padding: 20px;
}
</style>