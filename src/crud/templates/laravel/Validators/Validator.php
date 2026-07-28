<?php
namespace App\Domains\__NAMESPACE__\Validators;

use App\Models as Model;

class Validator
{
    public static function run($data, $id = null) {
        //check if item exists
        if ( $id ) {
            $item = Model\__MODEL_NAME__::find($id);
            if ( !$item ) {
                return __('__ITEM_NAME__ not found.');
            }
        }

        //validate request params
        $validator = \Validator::make($data, [
            'name' => 'required',
        ], [
            'name' => __('Name is required.'),
        ]);

        if ( $validator->fails() ) {
            return $validator->messages();
        }

        return true;
    }
}