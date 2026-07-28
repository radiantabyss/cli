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
            await Request.post('__URL__/create', fields);
            this.redirect();
        },

        redirect() {
            this.$router.push(localStorage.getItem('_previous_route') || '__URL__');
        },
    },
    async mounted() {
        if ( this.$route.params.id ) {
            let data = await Request.get(`__URL__/edit/${this.$route.params.id}`);
            this.item = data.item;
        }
        else {
            this.item = null;
        }
    },
}
</script>

<template>

<div>
    <div class="flex items-center space-between mb-10">
        <div class="crumbs">
            <router-link to="/"><sprite id="home" /></router-link>
            <sprite id="arrow-right" />
            <router-link to="__URL__"><t>__ITEM_NAME_PLURAL__</t></router-link>
            <sprite id="arrow-right" />
            <span><t>New __ITEM_NAME__</t></span>
        </div>
    </div>

    <Form :item="item"
        @submit="submit"
        @cancel="redirect"
        v-if="item !== false"
    />
</div>
</template>