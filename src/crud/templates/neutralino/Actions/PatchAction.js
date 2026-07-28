import PatchValidator from './../Validators/PatchValidator.js';
import PatchTransformer from './../Transformers/PatchTransformer.js';
import Presenter from './../Presenters/Presenter.js';

let self = {
    async run(id) {
        let data = Invoke.all();

        //validate request
        let validation = await PatchValidator.run(data);
        if ( validation !== true ) {
            return Response.error(validation);
        }

        data = await PatchTransformer.run(data, id);
        await Model.__MODEL_NAME__.update(data, {
            where: { id }
        });

        let item = await Model.__MODEL_NAME__.find(id);
        item = Presenter.run(item);

        return Response.success({ item });
    }
}