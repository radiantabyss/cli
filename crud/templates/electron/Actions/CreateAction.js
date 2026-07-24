import Validator from './../Validators/Validator.js';
import Transformer from './../Transformers/Transformer.js';
import Presenter from './../Presenters/Presenter.js';
let self = {
    async run() {
        let data = Invoke.all();

        //validate request
        let validation = await Validator.run(data);
        if ( validation !== true ) {
            return Response.error(validation);
        }

        data = await Transformer.run(data);
        let item = await Model.__MODEL_NAME__.create(data);
        item = Presenter.run(item);

        return Response.success({ item });
    },
}

export default self;