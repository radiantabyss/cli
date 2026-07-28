<script>
export default {
    name: 'Filters',
    mixins: [Mixins.Filters],
    data() {
        return {
            fields: {},
        }
    },
}
</script>

<template>
<div class="rows rows--filters">
    <a @click="clear" class="btn btn--small btn--outline clear-filters"><t>Clear Filters</t></a>

    <div class="row">
        <label><t>Name</t></label>
        <clearable v-model="fields.name" />
    </div>
</div>
</template>