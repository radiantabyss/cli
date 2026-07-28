import ListPresenter from './../Presenters/ListPresenter.js';

let self = {
    async run() {
        let items = await Model.__MODEL_NAME__.findAll();
        items = ListPresenter.run(items);

        return Response.success({ items });
    },
}

export default self;