let self = {
    allowed_fields: [],

    run(data) {
        for ( let key in data ) {
            if ( !self.allowed_fields.includes(key) ) {
                delete data[key];
            }
        }

        return data;
    },
}

export default self;