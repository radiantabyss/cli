let self = {
    async run(id) {
        let item = await Model.__MODEL_NAME__.find(id);
        if ( !item ) {
            return Response.error('__ITEM_NAME__ not found.');
        }

        Model.Panel.destroy({
            where: { id }
        });

        return Response.success();
    },
}

export default self;