let self = {
    async run(data, id = null) {
        //check if item exists
        if ( id ) {
            let item = await Model.__MODEL_NAME__.find();
            if ( !item ) {
                return `__ITEM_NAME__ not found.`;
            }
        }

        let validation = Validator.make(data, {
            'name': 'required',
        }, {
            'name.required': 'Name is required.',
        });

        if ( !validation.passes() ) {
            return validation.messages();
        }

        return true;
    },
}

export default self;