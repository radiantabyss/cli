<script>
import Form from './../Forms/Form.vue';

export default {
    components: { Form },
    data() {
        return {
            item: false,
        }
    },
    methods: {
        async submit(fields) {
            await Request.post(`__URL__/update/${this.$route.params.id}`, fields);
            this.redirect();
        },

        redirect() {
            this.$router.push(localStorage.getItem('_previous_route') || `__URL__/single/${this.$route.params.id}`);
        },
    },
    async mounted() {
        let data = await Request.get(`__URL__/edit/${this.$route.params.id}`);
        this.item = data.item;
    },
}
</script>

<template>

<div v-if="item">
    <div class="flex items-center space-between mb-10">
        <div class="crumbs">
            <router-link to="/"><sprite id="home" /></router-link>
            <sprite id="arrow-right" />
            <router-link to="__URL__"><t>__ITEM_NAME_PLURAL__</t></router-link>
            <sprite id="arrow-right" />
            <span><t>Edit __ITEM_NAME__</t> #{{ item.id }}</span>
        </div>
    </div>

    <Form :item="item"
        @submit="submit"
        @cancel="redirect"
        v-if="item !== false"
    />
</div>
</template>