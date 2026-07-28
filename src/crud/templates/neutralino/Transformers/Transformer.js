let self = {
    run(data, id = null) {
        delete data.id;
        return data;
    },
};

export default self;