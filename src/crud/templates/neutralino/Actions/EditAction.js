import EditPresenter from './../Presenters/EditPresenter.js';

let self = {
    async run(id) {
        let item = await Model.__MODEL_NAME__.find(id);
        if ( !item ) {
            return Response.error('__ITEM_NAME__ not found.');
        }

        item = EditPresenter.run(item);
        return Response.success({ item });
    },
}

export default self;