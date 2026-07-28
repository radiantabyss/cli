<?php
namespace App\Domains\__NAMESPACE__\Actions;

use Illuminate\Routing\Controller as Action;
use RA\Response;
use App\Models as Model;
use App\Domains\__NAMESPACE__\Presenters\Presenter;
use App\Domains\__NAMESPACE__\Transformers\Transformer;
use App\Domains\__NAMESPACE__\Validators\Validator;

class CreateAction extends Action
{
    public function run() {
        $data = \Request::all();

        $validation = Validator::run($data);
        if ( $validation !== true ) {
            return Response::error($validation);
        }

        $data = Transformer::run($data);
        $item = Model\__MODEL_NAME__::create($data);
        $item = Presenter::run($item);

        return Response::success(compact('item'));
    }
}